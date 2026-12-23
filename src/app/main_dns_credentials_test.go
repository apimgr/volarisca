package app

import (
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/apimgr/volarisca/src/config"
	"github.com/apimgr/volarisca/src/db"
	"github.com/apimgr/volarisca/src/ssl"
)

func TestDNSCredentialsValidationTimestampTracksConfiguration(t *testing.T) {
	store, err := db.OpenSQLite(filepath.Join(newMainTestDir(t), "server.db"), 1)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = store.Close() }()
	cfg := config.DefaultApplicationConfig()
	cfg.Server.SSL.LetsEncrypt.DNSProvider = "cloudflare"
	cfg.Server.SSL.LetsEncrypt.DNSCredentials = map[string]string{"CF_DNS_API_TOKEN": "enc:v1:first"}
	if err := refreshDNSCredentialsValidationState(store, cfg); err != nil {
		t.Fatalf("initialize DNS credential fingerprint: %v", err)
	}
	if err := recordDNSCredentialsValidated(store, cfg, time.Date(2026, 12, 18, 16, 0, 0, 0, time.UTC)); err != nil {
		t.Fatalf("record DNS credential validation: %v", err)
	}
	var stored []byte
	if err := store.QueryRow(`SELECT value FROM app_secrets WHERE name = ?`, dnsCredentialsValidatedAtName).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if got, want := string(db.DecodeAppSecret(dnsCredentialsValidatedAtName, stored)), "2026-12-18T16:00:00Z"; got != want {
		t.Fatalf("DNS credential validation time = %q, want %q", got, want)
	}
	if err := refreshDNSCredentialsValidationState(store, cfg); err != nil {
		t.Fatalf("refresh unchanged DNS credential fingerprint: %v", err)
	}
	if err := store.QueryRow(`SELECT value FROM app_secrets WHERE name = ?`, dnsCredentialsValidatedAtName).Scan(&stored); err != nil {
		t.Fatalf("unchanged credentials lost validation time: %v", err)
	}
	cfg.Server.SSL.LetsEncrypt.DNSCredentials["CF_DNS_API_TOKEN"] = "enc:v1:changed"
	if err := refreshDNSCredentialsValidationState(store, cfg); err != nil {
		t.Fatalf("refresh changed DNS credential fingerprint: %v", err)
	}
	if err := store.QueryRow(`SELECT value FROM app_secrets WHERE name = ?`, dnsCredentialsValidatedAtName).Scan(&stored); err != sql.ErrNoRows {
		t.Fatalf("changed credentials retained validation time: scan error = %v", err)
	}
	if err := recordDNSCredentialsValidated(store, cfg, time.Now().UTC()); err != nil {
		t.Fatalf("record validation after credential change: %v", err)
	}
	cfg.Server.SSL.LetsEncrypt.DNSProvider = "route53"
	if err := refreshDNSCredentialsValidationState(store, cfg); err != nil {
		t.Fatalf("refresh changed DNS provider fingerprint: %v", err)
	}
	if err := store.QueryRow(`SELECT value FROM app_secrets WHERE name = ?`, dnsCredentialsValidatedAtName).Scan(&stored); err != sql.ErrNoRows {
		t.Fatalf("changed provider retained validation time: scan error = %v", err)
	}
}

func TestRFC2136FileImportPersistsCredentialsAndPreservesFile(t *testing.T) {
	configDir := newMainTestDir(t)
	configPath := filepath.Join(configDir, "server.yml")
	cfg, err := config.LoadApplicationConfig(configPath)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Server.SSL.LetsEncrypt.DNSProvider = "rfc2136"
	keyPath := filepath.Join(configDir, "ssl", "dns.conf")
	if err := os.MkdirAll(filepath.Dir(keyPath), 0o700); err != nil {
		t.Fatal(err)
	}
	contents := "dns_rfc2136_server=ns.example.test\ndns_rfc2136_name=acme.example.test.\ndns_rfc2136_secret=c2VjcmV0\ndns_rfc2136_algorithm=HMAC-SHA512\n"
	if err := os.WriteFile(keyPath, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg.Server.SSL.LetsEncrypt.DNSCredentials = map[string]string{"DNSUPDATE_TSIG_FILE": "dns.conf"}
	changed := importRFC2136Credentials(cfg, configPath)
	if len(changed) != 4 {
		t.Fatalf("imported setting keys = %v, want four keys", changed)
	}
	fileAfter, err := os.ReadFile(keyPath)
	if err != nil || string(fileAfter) != contents {
		t.Fatalf("key file changed during import: err=%v", err)
	}
	reloaded, err := config.LoadApplicationConfig(configPath)
	if err != nil {
		t.Fatalf("reload imported config: %v", err)
	}
	decrypted, err := ssl.DecryptDNSCredentialsMap(reloaded.Server.Security.EncryptionKey, map[string]string{
		"DNSUPDATE_TSIG_KEY":       reloaded.Server.SSL.LetsEncrypt.DNSCredentials["DNSUPDATE_TSIG_KEY"],
		"DNSUPDATE_TSIG_SECRET":    reloaded.Server.SSL.LetsEncrypt.DNSCredentials["DNSUPDATE_TSIG_SECRET"],
		"DNSUPDATE_TSIG_ALGORITHM": reloaded.Server.SSL.LetsEncrypt.DNSCredentials["DNSUPDATE_TSIG_ALGORITHM"],
		"DNSUPDATE_NAMESERVER":     reloaded.Server.SSL.LetsEncrypt.DNSCredentials["DNSUPDATE_NAMESERVER"],
	})
	if err != nil {
		t.Fatalf("decrypt imported credentials: %v", err)
	}
	for key, want := range map[string]string{
		"DNSUPDATE_TSIG_KEY":       "acme.example.test.",
		"DNSUPDATE_TSIG_SECRET":    "c2VjcmV0",
		"DNSUPDATE_TSIG_ALGORITHM": "hmac-sha512.",
		"DNSUPDATE_NAMESERVER":     "ns.example.test:53",
	} {
		if got := decrypted[key]; got != want {
			t.Errorf("imported %s = %q, want %q", key, got, want)
		}
	}
	secretFile, err := os.ReadFile(filepath.Join(configDir, "secrets.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(secretFile), "c2VjcmV0") || !strings.Contains(string(secretFile), "enc:v1:") {
		t.Fatal("DNS credentials were not encrypted in secrets.yml")
	}
	serverFile, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(serverFile), "DNSUPDATE_TSIG_FILE: dns.conf") || strings.Contains(string(serverFile), "c2VjcmV0") || strings.Contains(string(secretFile), "dns.conf") {
		t.Fatal("key-file path was not retained in server.yml or a credential was written there")
	}
	if changed = importRFC2136Credentials(reloaded, configPath); len(changed) != 0 {
		t.Fatalf("unchanged key file updated settings: %v", changed)
	}
	updatedContents := strings.Replace(contents, "c2VjcmV0", "c2VjcmV0Mg", 1)
	if err := os.WriteFile(keyPath, []byte(updatedContents), 0o600); err != nil {
		t.Fatal(err)
	}
	changed = importRFC2136Credentials(reloaded, configPath)
	if len(changed) != 1 || !strings.HasSuffix(changed[0], ".DNSUPDATE_TSIG_SECRET") {
		t.Fatalf("changed file updated keys = %v, want only the changed secret", changed)
	}
	reloaded, err = config.LoadApplicationConfig(configPath)
	if err != nil {
		t.Fatalf("reload changed import: %v", err)
	}
	decrypted, err = ssl.DecryptDNSCredentialsMap(reloaded.Server.Security.EncryptionKey, map[string]string{
		"DNSUPDATE_TSIG_SECRET": reloaded.Server.SSL.LetsEncrypt.DNSCredentials["DNSUPDATE_TSIG_SECRET"],
	})
	if err != nil {
		t.Fatalf("decrypt changed credentials: %v", err)
	}
	if got := decrypted["DNSUPDATE_TSIG_SECRET"]; got != "c2VjcmV0Mg" {
		t.Fatalf("changed file secret = %q, want updated value", got)
	}
}
