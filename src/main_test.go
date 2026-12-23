package main

import (
	"bytes"
	"errors"
	"testing"

	"github.com/apimgr/volarisca/src/app"
	"github.com/apimgr/volarisca/src/config"
)

func TestRunErrorExitCodeReportsUsageErrors(t *testing.T) {
	var stderr bytes.Buffer
	code := runErrorExitCode(&stderr, "volarisca", config.UsageError{Err: errors.New("missing maintenance mode target")})
	if code != 2 {
		t.Fatalf("runErrorExitCode() = %d, want 2", code)
	}
	if got, want := stderr.String(), "volarisca: missing maintenance mode target\nRun volarisca --help for usage.\n"; got != want {
		t.Fatalf("stderr = %q, want %q", got, want)
	}
}

func TestRunErrorExitCodeReportsGeneralErrors(t *testing.T) {
	var stderr bytes.Buffer
	code := runErrorExitCode(&stderr, "volarisca", errors.New("startup failed"))
	if code != 1 {
		t.Fatalf("runErrorExitCode() = %d, want 1", code)
	}
	if got, want := stderr.String(), "volarisca: startup failed\n"; got != want {
		t.Fatalf("stderr = %q, want %q", got, want)
	}
}

func TestRunErrorExitCodePreservesExplicitExitStatus(t *testing.T) {
	var stderr bytes.Buffer
	code := runErrorExitCode(&stderr, "volarisca", app.ExitError{Code: 75})
	if code != 75 || stderr.Len() != 0 {
		t.Fatalf("runErrorExitCode() = %d, stderr=%q; want 75 and no duplicate diagnostic", code, stderr.String())
	}
}

func TestRunErrorExitCodeReportsOutputFailure(t *testing.T) {
	var stderr bytes.Buffer
	code := runErrorExitCode(&stderr, "volarisca", app.OutputWriteError{Err: errors.New("closed pipe")})
	if code != 74 {
		t.Fatalf("runErrorExitCode() = %d, want 74", code)
	}
	if got, want := stderr.String(), "Error: cannot write to standard output: closed pipe\n"; got != want {
		t.Fatalf("stderr = %q, want %q", got, want)
	}
}
