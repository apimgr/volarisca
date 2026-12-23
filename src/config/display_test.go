package config

import (
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadApplicationConfigForDisplayMergesAndMasksWithoutWriting(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "server.d"), 0o700); err != nil {
		t.Fatal(err)
	}
	mainPath := filepath.Join(dir, "server.yml")
	if err := os.WriteFile(mainPath, []byte("server:\n  mode: production\ndb:\n  driver: postgres\n  url: postgresql://dbuser:database-secret@db.example:5432/airports?authToken=url-token\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	dropInPath := filepath.Join(dir, "server.d", "20-mode.yml")
	if err := os.WriteFile(dropInPath, []byte("server:\n  mode: development\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	secretsPath := filepath.Join(dir, "secrets.yml")
	if err := os.WriteFile(secretsPath, []byte("server:\n  token: operator-secret-value\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	values, err := LoadApplicationConfigForDisplay(dir)
	if err != nil {
		t.Fatalf("LoadApplicationConfigForDisplay(): %v", err)
	}
	byPath := make(map[string]ConfigDisplayValue, len(values))
	for _, value := range values {
		byPath[value.Path] = value
	}
	if got := byPath["server.mode"]; got.Value != "development" || got.Source != dropInPath {
		t.Errorf("server.mode = %+v, want drop-in value and source", got)
	}
	if got := byPath["server.token"]; got.Value != "********" || got.Source != secretsPath {
		t.Errorf("server.token = %+v, want masked secrets-file value", got)
	}
	for _, value := range values {
		if strings.HasSuffix(value.Path, ".url") && strings.Contains(value.Value, "db.example") {
			parsed, err := url.Parse(value.Value)
			if err != nil {
				t.Errorf("parse redacted connection string: %v", err)
				continue
			}
			password, hasPassword := parsed.User.Password()
			if !hasPassword || password != "********" || parsed.Query().Get("authToken") != "********" || strings.Contains(value.Value, "database-secret") || strings.Contains(value.Value, "url-token") {
				t.Errorf("connection string was not safely redacted: %s", value.Value)
			}
		}
	}
	for _, value := range values {
		if strings.Contains(value.Value, "operator-secret-value") {
			t.Fatal("configuration display exposed the operator token")
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "server.yml.bak")); !os.IsNotExist(err) {
		t.Fatalf("display created a migration backup: %v", err)
	}
	for _, path := range []string{mainPath, dropInPath, secretsPath} {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatalf("stat %s: %v", path, err)
		}
		if info.Mode().Perm() != 0o644 {
			t.Errorf("display changed %s mode to %o", path, info.Mode().Perm())
		}
	}
}

func TestLoadApplicationConfigForDisplayDoesNotCreateFirstRunFiles(t *testing.T) {
	dir := t.TempDir()
	if _, err := LoadApplicationConfigForDisplay(dir); err != nil {
		t.Fatalf("LoadApplicationConfigForDisplay(): %v", err)
	}
	for _, name := range []string{"server.yml", "secrets.yml"} {
		if _, err := os.Stat(filepath.Join(dir, name)); !os.IsNotExist(err) {
			t.Errorf("display created %s: %v", name, err)
		}
	}
}
