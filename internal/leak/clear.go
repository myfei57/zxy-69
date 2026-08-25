package leak

func (d *Detector) Clear() {
	d.active = false
	d.fan.SetLatch(false)
	d.fan.SetSpeed(d.normalSpeed)
}
