package sink

type Sink struct{ b []byte }

func (s *Sink) Write(p []byte) (int, error) {
	if s == nil {
		return 0, nil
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
