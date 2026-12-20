package server

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/apimgr/volarisca/src/common/datasource"
	"github.com/go-chi/chi/v5"
)

const metarEndpoint = "https://aviationweather.gov/api/data/metar"
const metarSourceURL = "https://aviationweather.gov/data/metar/"
const metarCacheTTL = 10 * time.Minute

var icaoPattern = regexp.MustCompile(`^[A-Z][A-Z0-9]{3}$`)

type metarResponse struct {
	Station        string `json:"station"`
	RawReport      string `json:"rawReport"`
	ObservedAt     string `json:"observedAt"`
	FlightCategory string `json:"flightCategory,omitempty"`
	Source         string `json:"source"`
	SourceURL      string `json:"sourceUrl"`
	RetrievedAt    string `json:"retrievedAt"`
	Stale          bool   `json:"stale"`
}

type awcMetar struct {
	ICAO     string          `json:"icaoId"`
	Raw      string          `json:"rawOb"`
	Time     json.RawMessage `json:"obsTime"`
	Category string          `json:"fltCat"`
}

var metarLimit = struct {
	sync.Mutex
	started time.Time
	count   int
}{}

var awcHTTPClient = &http.Client{CheckRedirect: func(next *http.Request, via []*http.Request) error {
	if next.URL.Scheme != "https" || next.URL.Host != "aviationweather.gov" || len(via) > 2 {
		return http.ErrUseLastResponse
	}
	return nil
}}

func allowMetarRequest(now time.Time) bool {
	metarLimit.Lock()
	defer metarLimit.Unlock()
	if now.Sub(metarLimit.started) >= time.Minute || metarLimit.started.IsZero() {
		metarLimit.started, metarLimit.count = now, 0
	}
	if metarLimit.count >= 50 {
		return false
	}
	metarLimit.count++
	return true
}

func (s *Server) handleAirportMetar(w http.ResponseWriter, r *http.Request) {
	ident := strings.ToUpper(strings.TrimSpace(chi.URLParam(r, "ident")))
	airport, err := s.airports.GetByCode(ident)
	if err != nil || s.airportDenied(r, airport) {
		s.respondError(w, r, http.StatusNotFound, "NOT_FOUND", "errors.airport_not_found", "ident", ident)
		return
	}
	station := strings.ToUpper(strings.TrimSpace(airport.ICAO))
	if !icaoPattern.MatchString(station) {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	key := "data:metar:" + station
	if s.cache != nil {
		if raw, cacheErr := s.cache.Get(r.Context(), key); cacheErr == nil {
			var cached metarResponse
			if json.Unmarshal(raw, &cached) == nil {
				retrieved, parseErr := time.Parse(time.RFC3339, cached.RetrievedAt)
				age := time.Since(retrieved)
				if parseErr == nil && age < time.Minute {
					s.respondItem(w, http.StatusOK, cached)
					return
				}
				if parseErr == nil && age <= metarCacheTTL {
					if report, fetchErr := fetchAWCMetar(r.Context(), station); fetchErr == nil {
						if report == nil {
							_ = s.cache.Delete(r.Context(), key)
							w.WriteHeader(http.StatusNoContent)
							return
						}
						cached = *report
						if encoded, marshalErr := json.Marshal(cached); marshalErr == nil {
							_ = s.cache.Set(r.Context(), key, encoded, metarCacheTTL)
						}
						s.respondItem(w, http.StatusOK, cached)
						return
					}
					cached.Stale = true
					s.respondItem(w, http.StatusOK, cached)
					return
				}
			}
		}
	}
	report, err := fetchAWCMetar(r.Context(), station)
	if err != nil {
		s.respondError(w, r, http.StatusServiceUnavailable, "METAR_UNAVAILABLE", "errors.service_unavailable")
		return
	}
	if report == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if s.cache != nil {
		if encoded, marshalErr := json.Marshal(report); marshalErr == nil {
			_ = s.cache.Set(r.Context(), key, encoded, metarCacheTTL)
		}
	}
	s.respondItem(w, http.StatusOK, report)
}

func fetchAWCMetar(parent context.Context, station string) (*metarResponse, error) {
	if !icaoPattern.MatchString(station) || !allowMetarRequest(time.Now()) {
		return nil, fmt.Errorf("METAR request limit reached")
	}
	endpoint, _ := url.Parse(metarEndpoint)
	query := endpoint.Query()
	query.Set("ids", station)
	query.Set("format", "json")
	endpoint.RawQuery = query.Encode()
	ctx, cancel := context.WithTimeout(parent, 8*time.Second)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Accept", "application/json")
	request.Header.Set("User-Agent", "Volarisca/"+Version+" (public METAR lookup)")
	response, err := awcHTTPClient.Do(request)
	if err != nil {
		datasource.RecordFailure("", "metar_awc")
		return nil, err
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode == http.StatusNotFound || response.StatusCode == http.StatusGone {
		datasource.ReportHTTPStatus("", "metar_awc", metarEndpoint, response.StatusCode, time.Now())
		return nil, fmt.Errorf("AWC source returned HTTP %d", response.StatusCode)
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		datasource.RecordFailure("", "metar_awc")
		return nil, fmt.Errorf("AWC returned HTTP %d", response.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, 64*1024+1))
	if err != nil || len(body) > 64*1024 {
		datasource.RecordFailure("", "metar_awc")
		return nil, fmt.Errorf("invalid AWC response size")
	}
	var entries []awcMetar
	if err := json.Unmarshal(body, &entries); err != nil {
		datasource.RecordFailure("", "metar_awc")
		return nil, err
	}
	if len(entries) == 0 {
		datasource.MarkHealthy("", "metar_awc")
		return nil, nil
	}
	entry := entries[0]
	if !strings.EqualFold(entry.ICAO, station) || strings.TrimSpace(entry.Raw) == "" {
		datasource.RecordFailure("", "metar_awc")
		return nil, fmt.Errorf("invalid AWC METAR record")
	}
	observed, err := parseAWCObservationTime(entry.Time)
	if err != nil {
		datasource.RecordFailure("", "metar_awc")
		return nil, err
	}
	datasource.MarkHealthy("", "metar_awc")
	return &metarResponse{Station: station, RawReport: strings.TrimSpace(entry.Raw), ObservedAt: observed.UTC().Format(time.RFC3339), FlightCategory: strings.ToUpper(entry.Category), Source: "NOAA Aviation Weather Center", SourceURL: metarSourceURL + "?id=" + station, RetrievedAt: time.Now().UTC().Format(time.RFC3339)}, nil
}

func parseAWCObservationTime(raw json.RawMessage) (time.Time, error) {
	var text string
	if err := json.Unmarshal(raw, &text); err == nil {
		return time.Parse(time.RFC3339, text)
	}
	var unix int64
	if err := json.Unmarshal(raw, &unix); err != nil {
		return time.Time{}, fmt.Errorf("invalid AWC observation time")
	}
	return time.Unix(unix, 0).UTC(), nil
}
