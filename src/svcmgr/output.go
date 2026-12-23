package svcmgr

import (
	"fmt"
	"io"
	"os"
)

func writeServiceOutput(writer io.Writer, data []byte) error {
	n, err := writer.Write(data)
	if err == nil && n != len(data) {
		return io.ErrShortWrite
	}
	return err
}

func serviceStdout(data []byte) {
	if err := writeServiceOutput(os.Stdout, data); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "Error: cannot write to standard output: %v\n", err)
		os.Exit(74)
	}
}

func serviceStdoutf(format string, values ...any) {
	serviceStdout([]byte(fmt.Sprintf(format, values...)))
}

func serviceStdoutln(values ...any) {
	serviceStdout([]byte(fmt.Sprintln(values...)))
}

