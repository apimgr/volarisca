package datasource_test

import (
	"net/url"
	"testing"

	"github.com/apimgr/volarisca/src/app"
	"github.com/apimgr/volarisca/src/common/datasource"
	"github.com/apimgr/volarisca/src/geoip"
	"github.com/apimgr/volarisca/src/security/cve"
	"github.com/apimgr/volarisca/src/server"
)

func TestConfiguredSourceURLsAreValidHTTPS(t *testing.T) {
	sources := append([]datasource.SourceURL{}, geoip.SourceURLs()...)
	sources = append(sources, cve.SourceURLs()...)
	sources = append(sources, server.SourceURLs()...)
	sources = append(sources, app.SourceURLs()...)
	for _, source := range sources {
		t.Run(source.ID, func(t *testing.T) {
			parsed, err := url.ParseRequestURI(source.URL)
			if err != nil {
				t.Fatalf("parse source URL %q: %v", source.URL, err)
			}
			if parsed.Scheme != "https" || parsed.Hostname() == "" {
				t.Fatalf("source URL must use HTTPS and include a host: %q", source.URL)
			}
		})
	}
}
