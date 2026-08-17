package sink_test

import (
	"testing"
	"example.com/writenil/internal/sink"
)

func TestNilWrite(t *testing.T) {
	var s *sink.Sink
	if _, err := s.Write([]byte("a")); err != nil {
		t.Fatal(err)
	}
	if s.String() != "" {
		t.Fatal("want empty")
	}
}
