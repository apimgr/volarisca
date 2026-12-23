package app

import (
	"errors"
	"io"
	"testing"
)

func TestWriteCommandOutputReturnsWriterFailures(t *testing.T) {
	want := errors.New("closed pipe")
	if err := writeCommandOutput(failedCommandWriter{err: want}, []byte("requested output")); !errors.Is(err, want) {
		t.Fatalf("writeCommandOutput error = %v, want %v", err, want)
	}
	if err := writeCommandOutput(shortCommandWriter{}, []byte("requested output")); !errors.Is(err, io.ErrShortWrite) {
		t.Fatalf("short write error = %v, want %v", err, io.ErrShortWrite)
	}
}

type failedCommandWriter struct{ err error }

func (writer failedCommandWriter) Write([]byte) (int, error) { return 0, writer.err }

type shortCommandWriter struct{}

func (shortCommandWriter) Write([]byte) (int, error) { return 1, nil }
