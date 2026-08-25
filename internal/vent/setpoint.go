package vent

import "sync"

type Setpoint struct {
	mu    sync.RWMutex
	value float64
}

func NewSetpoint() *Setpoint {
	return &Setpoint{}
}

func (s *Setpoint) Set(value float64) {
	s.mu.Lock()
	s.value = value
	s.mu.Unlock()
}

func (s *Setpoint) Get() float64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.value
}
