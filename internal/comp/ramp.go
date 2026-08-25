package comp

import "errors"

var errBankBlocked = errors.New("target bank rejected the charge")

type RampGate interface {
	AllowRamp(bankID string, target float64) bool
}

func (c *Compressor) ramp(target float64) {
	if c.outlet != nil {
		c.outlet.Set(target)
	}
	c.running = true
}

func (c *Compressor) Ramp(bankID string, target float64, gate RampGate) error {
	if gate == nil || !gate.AllowRamp(bankID, target) {
		return errBankBlocked
	}
	c.ramp(target)
	return nil
}

func (c *Compressor) Charge(bankID string, target float64, gate RampGate) error {
	if gate == nil || !gate.AllowRamp(bankID, target) {
		return errBankBlocked
	}
	c.ramp(target)
	return nil
}
