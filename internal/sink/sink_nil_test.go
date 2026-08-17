package sink_test

import (
	"testing"

	"example.com/writenil/internal/sink"
)

// TestNilReceiverSafe is an independent regression test ensuring that calling
// Write and String on a nil *Sink does not panic and is handled safely,
// per the package convention that an uninitialized sink acts as a discard.
func TestNilReceiverSafe(t *testing.T) {
	var s *sink.Sink

	// Writing to a nil sink must not panic.
	n, err := s.Write([]byte("hello"))
	if err != nil {
		t.Fatalf("unexpected error writing to nil sink: %v", err)
	}
	if n != len("hello") {
		t.Fatalf("want %d, got %d", len("hello"), n)
	}

	// String on a nil sink must not panic and must be empty.
	if got := s.String(); got != "" {
		t.Fatalf("want empty, got %q", got)
	}
}
