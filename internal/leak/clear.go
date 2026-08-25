package leak

func (d *Detector) Clear() {
	d.active = false
}
