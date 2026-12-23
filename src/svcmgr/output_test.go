package svcmgr

import (
	"errors"
	"io"
	"testing"
)

func TestWriteServiceOutputReturnsWriterFailures(t *testing.T) {
	want := errors.New("closed pipe")
	if err := writeServiceOutput(failedServiceWriter{err: want}, []byte("service status")); !errors.Is(err, want) {
		t.Fatalf("writeServiceOutput error = %v, want %v", err, want)
	}
	if err := writeServiceOutput(shortServiceWriter{}, []byte("service status")); !errors.Is(err, io.ErrShortWrite) {
		t.Fatalf("short write error = %v, want %v", err, io.ErrShortWrite)
	}
}

type failedServiceWriter struct{ err error }

func (writer failedServiceWriter) Write([]byte) (int, error) { return 0, writer.err }

type shortServiceWriter struct{}

func (shortServiceWriter) Write([]byte) (int, error) { return 1, nil }
