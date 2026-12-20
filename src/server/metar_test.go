package server

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
)

type metarTestRoundTripper struct{ body string }

func (transport metarTestRoundTripper) RoundTrip(request *http.Request) (*http.Response, error) {
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(transport.body)),
		Request:    request,
	}, nil
}

func TestParseAWCObservationTime(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  time.Time
		valid bool
	}{
		{name: "unix seconds", input: `1741022160`, want: time.Unix(1741022160, 0).UTC(), valid: true},
		{name: "RFC3339", input: `"2025-03-04T05:16:00Z"`, want: time.Date(2025, time.March, 4, 5, 16, 0, 0, time.UTC), valid: true},
		{name: "invalid", input: `"not-a-time"`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := parseAWCObservationTime(json.RawMessage(test.input))
			if (err == nil) != test.valid {
				t.Fatalf("parseAWCObservationTime() error = %v, valid = %t", err, test.valid)
			}
			if test.valid && !got.Equal(test.want) {
				t.Fatalf("parseAWCObservationTime() = %s, want %s", got, test.want)
			}
		})
	}
}

func TestICAOStationValidation(t *testing.T) {
	for _, test := range []struct {
		station string
		valid   bool
	}{
		{station: "KJFK", valid: true}, {station: "EGLL", valid: true},
		{station: "JFK"}, {station: "KJFK/"}, {station: "https"},
	} {
		if got := icaoPattern.MatchString(test.station); got != test.valid {
			t.Errorf("icaoPattern.MatchString(%q) = %t, want %t", test.station, got, test.valid)
		}
	}
}

func TestAirportMetarEmptyRefreshDoesNotServeStaleReport(t *testing.T) {
	server := newTestServer(t)
	cached := metarResponse{
		Station:     "KJFK",
		RawReport:   "METAR KJFK 010000Z 00000KT 10SM CLR 20/10 A2992",
		ObservedAt:  time.Now().Add(-2 * time.Minute).UTC().Format(time.RFC3339),
		Source:      "NOAA Aviation Weather Center",
		SourceURL:   metarSourceURL + "?id=KJFK",
		RetrievedAt: time.Now().Add(-2 * time.Minute).UTC().Format(time.RFC3339),
	}
	encoded, err := json.Marshal(cached)
	if err != nil {
		t.Fatalf("marshal cached METAR: %v", err)
	}
	if err := server.cache.Set(context.Background(), "data:metar:KJFK", encoded, metarCacheTTL); err != nil {
		t.Fatalf("seed cached METAR: %v", err)
	}
	previousClient := awcHTTPClient
	metarLimit.Lock()
	previousStarted, previousCount := metarLimit.started, metarLimit.count
	metarLimit.started = time.Time{}
	metarLimit.count = 0
	metarLimit.Unlock()
	awcHTTPClient = &http.Client{Transport: metarTestRoundTripper{body: `[]`}}
	t.Cleanup(func() {
		awcHTTPClient = previousClient
		metarLimit.Lock()
		metarLimit.started = previousStarted
		metarLimit.count = previousCount
		metarLimit.Unlock()
	})
	routeContext := chi.NewRouteContext()
	routeContext.URLParams.Add("ident", "KJFK")
	request := httptest.NewRequest(http.MethodGet, "/api/v1/airports/KJFK/metar", nil).WithContext(context.WithValue(context.Background(), chi.RouteCtxKey, routeContext))
	response := httptest.NewRecorder()
	server.handleAirportMetar(response, request)
	if response.Code != http.StatusNoContent {
		t.Fatalf("empty AWC response status = %d, want %d", response.Code, http.StatusNoContent)
	}
	if _, err := server.cache.Get(context.Background(), "data:metar:KJFK"); err == nil {
		t.Fatal("stale METAR remained cached after AWC confirmed no report")
	}
}
