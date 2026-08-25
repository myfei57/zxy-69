package comp

import "math"

func (c *Compressor) Setpoint(target float64) bool {
	if target < 0 {
		return false
	}
	c.outlet.Set(target)
	return true
}

func (c *Compressor) AtTarget(target float64, tolerance float64) bool {
	if tolerance < 0 {
		tolerance = 0
	}
	return math.Abs(c.Outlet()-target) <= tolerance
}
