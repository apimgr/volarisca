package app

import (
	"errors"
	"fmt"
	"io"
	"os"
)

type OutputWriteError struct{ Err error }

func (err OutputWriteError) Error() string {
	return fmt.Sprintf("cannot write to standard output: %v", err.Err)
}

func (err OutputWriteError) Unwrap() error { return err.Err }

func writeCommandOutput(writer io.Writer, data []byte) error {
	n, err := writer.Write(data)
	if err == nil && n != len(data) {
		return io.ErrShortWrite
	}
	return err
}

func writeStdout(data []byte) {
	if err := writeCommandOutput(os.Stdout, data); err != nil {
		var outputErr OutputWriteError
		if !errors.As(err, &outputErr) {
			err = OutputWriteError{Err: err}
		}
		_, _ = fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(74)
	}
}

func writeStdoutf(format string, values ...any) {
	writeStdout([]byte(fmt.Sprintf(format, values...)))
}

func writeStdoutln(values ...any) {
	writeStdout([]byte(fmt.Sprintln(values...)))
}
