package sink

type Sink struct{ b []byte }

func (s *Sink) Write(p []byte) (int, error) {
	if s == nil {
		// A nil Sink has nowhere to write to; treat it as a discard
		// sink rather than dereferencing the nil receiver.
		return len(p), nil
	}
	s.b = append(s.b, p...)
	return len(p), nil
}

func (s *Sink) String() string {
	if s == nil {
		return ""
	}
	return string(s.b)
}
