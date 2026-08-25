package leak

func (d *Detector) Latched() bool {
	return d.fan.Latch()
}
