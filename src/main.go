package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/apimgr/volarisca/src/app"
	"github.com/apimgr/volarisca/src/config"
	"github.com/apimgr/volarisca/src/ssl"
)

func main() {
	if ssl.DNSProviderWorkerRequested() {
		if err := ssl.RunDNSProviderWorker(os.Stdin, os.Stdout); err != nil {
			fmt.Fprintf(os.Stderr, "Error: cannot write to standard output: %v\n", err)
			os.Exit(74)
		}
		return
	}
	cfg, err := config.Load(os.Args[1:])
	if err != nil {
		binaryName := filepath.Base(os.Args[0])
		var outputErr config.OutputWriteError
		if errors.As(err, &outputErr) {
			fmt.Fprintf(os.Stderr, "Error: %v\n", outputErr)
			os.Exit(74)
		}
		fmt.Fprintf(os.Stderr, "%s: %v\n", binaryName, err)
		var usageError config.UsageError
		if errors.As(err, &usageError) {
			fmt.Fprintf(os.Stderr, "Run %s --help for usage.\n", binaryName)
			os.Exit(2)
		}
		os.Exit(78)
	}
	cfg.Version = Version
	cfg.CommitID = CommitID
	cfg.BuildEpoch = BuildEpoch
	cfg.OfficialSite = OfficialSite
	cfg.Launch.BinaryName = filepath.Base(os.Args[0])
	if err := app.Run(context.Background(), *cfg); err != nil {
		os.Exit(runErrorExitCode(os.Stderr, cfg.Launch.BinaryName, err))
	}
}

func runErrorExitCode(stderr io.Writer, binaryName string, err error) int {
	var exitError app.ExitError
	if errors.As(err, &exitError) {
		return exitError.Code
	}
	var appOutputError app.OutputWriteError
	var configOutputError config.OutputWriteError
	if errors.As(err, &appOutputError) {
		_, _ = fmt.Fprintf(stderr, "Error: %v\n", appOutputError)
		return 74
	}
	if errors.As(err, &configOutputError) {
		_, _ = fmt.Fprintf(stderr, "Error: %v\n", configOutputError)
		return 74
	}
	if _, writeErr := fmt.Fprintf(stderr, "%s: %v\n", binaryName, err); writeErr != nil {
		return 1
	}
	var usageError config.UsageError
	if errors.As(err, &usageError) {
		if _, writeErr := fmt.Fprintf(stderr, "Run %s --help for usage.\n", binaryName); writeErr != nil {
			return 1
		}
		return 2
	}
	return 1
}
