package sink

type Sink struct{ b []byte }

func (s *Sink) Write(p []byte) (int, error) {
	s.b = append(s.b, p...)
	return len(p), nil
}

func (s *Sink) String() string { return string(s.b) }
