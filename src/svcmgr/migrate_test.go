package svcmgr

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/apimgr/volarisca/src/paths"
)

func writeLegacyServiceFixture(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	content := "ExecStart=/usr/local/bin/" + paths.LegacyInternalName + "\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
}

func TestMigrateLegacySystemdServiceStopsOldAndStartsNew(t *testing.T) {
	oldPath := filepath.Join(t.TempDir(), "airports.service")
	writeLegacyServiceFixture(t, oldPath)
	var calls []string
	run := func(name string, args ...string) error {
		calls = append(calls, strings.Join(append([]string{name}, args...), " "))
		return nil
	}
	if err := migrateLegacySystemdService(oldPath, appName, run); err != nil {
		t.Fatalf("migrateLegacySystemdService: %v", err)
	}
	want := []string{
		"systemctl is-active --quiet airports",
		"systemctl is-enabled --quiet airports",
		"systemctl stop airports",
		"systemctl disable airports",
		"systemctl start volarisca",
		"systemctl daemon-reload",
	}
	if !reflect.DeepEqual(calls, want) {
		t.Fatalf("service commands = %v, want %v", calls, want)
	}
	if _, err := os.Stat(oldPath); !os.IsNotExist(err) {
		t.Fatalf("legacy unit still exists: %v", err)
	}
}

func TestMigrateLegacySystemdServiceDoesNotStartInactiveUnit(t *testing.T) {
	oldPath := filepath.Join(t.TempDir(), "airports.service")
	writeLegacyServiceFixture(t, oldPath)
	var calls []string
	run := func(name string, args ...string) error {
		command := strings.Join(append([]string{name}, args...), " ")
		calls = append(calls, command)
		if command == "systemctl is-active --quiet airports" || command == "systemctl is-enabled --quiet airports" {
			return errors.New("inactive")
		}
		return nil
	}
	if err := migrateLegacySystemdService(oldPath, appName, run); err != nil {
		t.Fatalf("migrateLegacySystemdService: %v", err)
	}
	for _, call := range calls {
		if call == "systemctl start volarisca" {
			t.Fatal("inactive legacy service caused the new service to start")
		}
	}
}

func TestMigrateLegacySystemdServiceRefusesUnrelatedUnit(t *testing.T) {
	oldPath := filepath.Join(t.TempDir(), "airports.service")
	if err := os.WriteFile(oldPath, []byte("ExecStart=/custom/server\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	called := false
	run := func(string, ...string) error {
		called = true
		return nil
	}
	if err := migrateLegacySystemdService(oldPath, appName, run); err == nil {
		t.Fatal("unrelated legacy unit was accepted")
	}
	if called {
		t.Fatal("service command ran for an unrelated unit")
	}
}

func TestMigrateLegacyLaunchdServiceUnloadLoadAndRemove(t *testing.T) {
	dir := t.TempDir()
	oldPath := filepath.Join(dir, "io.github.apimgr.airports.plist")
	newPath := filepath.Join(dir, "io.github.apimgr.volarisca.plist")
	writeLegacyServiceFixture(t, oldPath)
	var calls []string
	run := func(name string, args ...string) error {
		calls = append(calls, strings.Join(append([]string{name}, args...), " "))
		return nil
	}
	if err := migrateLegacyLaunchdService(oldPath, newPath, "io.github.apimgr.airports", "io.github.apimgr.volarisca", run); err != nil {
		t.Fatalf("migrateLegacyLaunchdService: %v", err)
	}
	want := []string{
		"launchctl list io.github.apimgr.airports",
		"launchctl unload " + oldPath,
		"launchctl list io.github.apimgr.volarisca",
	}
	if !reflect.DeepEqual(calls, want) {
		t.Fatalf("service commands = %v, want %v", calls, want)
	}
	if _, err := os.Stat(oldPath); !os.IsNotExist(err) {
		t.Fatalf("legacy plist still exists: %v", err)
	}
}

func TestMigrateLegacyS6ServiceRetainsFilesWhenStopFails(t *testing.T) {
	root := t.TempDir()
	oldDir := filepath.Join(root, "sv", "airports")
	scanDir := filepath.Join(root, "service")
	writeLegacyServiceFixture(t, filepath.Join(oldDir, "run"))
	if err := os.MkdirAll(scanDir, 0o700); err != nil {
		t.Fatal(err)
	}
	linkPath := filepath.Join(scanDir, "airports")
	if err := os.Symlink(oldDir, linkPath); err != nil {
		t.Fatal(err)
	}
	stopErr := errors.New("s6 stop failed")
	run := func(name string, args ...string) error {
		if name == "s6-svc" {
			return stopErr
		}
		return nil
	}
	if err := migrateLegacyS6ServiceAt(oldDir, scanDir, run); !errors.Is(err, stopErr) {
		t.Fatalf("migration error = %v, want stop failure", err)
	}
	if _, err := os.Lstat(linkPath); err != nil {
		t.Fatalf("legacy s6 link was removed after stop failure: %v", err)
	}
	if _, err := os.Stat(filepath.Join(oldDir, "run")); err != nil {
		t.Fatalf("legacy s6 service files were removed after stop failure: %v", err)
	}
}
