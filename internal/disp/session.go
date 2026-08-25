package disp

type Session struct {
	ID       string
	Target   float64
	Delivered float64
	Closed   bool
}

func (d *Dispenser) StartSession(id string, target float64) Session {
	return Session{ID: id, Target: target}
}

func (s *Session) Record(amount float64) {
	if amount < 0 {
		return
	}
	s.Delivered += amount
}

func (s *Session) Complete() bool {
	return s.Closed || s.Delivered >= s.Target
}

func (s *Session) Close() {
	s.Closed = true
}
