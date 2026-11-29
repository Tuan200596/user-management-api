package logger

import (
	"bytes"
	"errors"
	"io"
	"testing"
)

func TestPrettyJSONWriterWrite(t *testing.T) {
	var output bytes.Buffer

	writer := PrettyJSONWriter{
		Writer: &output,
	}

	input := []byte(`{"level":"info","message":"test"}`)

	n, err := writer.Write(input)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if n != len(input) {
		t.Fatalf(
			"expected %d bytes, got %d",
			len(input),
			n,
		)
	}

	if output.Len() <= len(input) {
		t.Fatal("expected formatted JSON output")
	}
}

func TestPrettyJSONWriterInvalidJSON(t *testing.T) {
	var output bytes.Buffer

	writer := PrettyJSONWriter{
		Writer: &output,
	}

	input := []byte("plain text")

	n, err := writer.Write(input)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if n != len(input) {
		t.Fatalf(
			"expected %d bytes, got %d",
			len(input),
			n,
		)
	}

	if !bytes.Equal(output.Bytes(), input) {
		t.Fatal("expected original input")
	}
}

type shortWriter struct{}

func (shortWriter) Write(p []byte) (int, error) {
	return len(p) - 1, nil
}

func TestPrettyJSONWriterShortWrite(t *testing.T) {
	writer := PrettyJSONWriter{
		Writer: shortWriter{},
	}

	_, err := writer.Write(
		[]byte(`{"message":"test"}`),
	)

	if !errors.Is(err, io.ErrShortWrite) {
		t.Fatalf(
			"expected io.ErrShortWrite, got %v",
			err,
		)
	}
}
