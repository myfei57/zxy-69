package comp

import "errors"

var errNotIsolated = errors.New("bank is not isolated")

type IsolationGate interface {
	Isolated() bool
}

func (c *Compressor) stop() {
	c.running = false
	if c.outlet != nil {
		c.outlet.Set(0)
	}
}

func (c *Compressor) StopAfterIsolation(gate IsolationGate) error {
	if gate == nil || !gate.Isolated() {
		return errNotIsolated
	}
	c.stop()
	return nil
}

func (c *Compressor) StopFlow(gate IsolationGate) error {
	if gate == nil || !gate.Isolated() {
		return errNotIsolated
	}
	c.stop()
	return nil
}
