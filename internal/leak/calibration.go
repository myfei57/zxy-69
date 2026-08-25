package leak

func (d *Detector) Calibrate(normal float64) float64 {
	if normal < 0 {
		normal = 0
	}
	d.normalSpeed = normal
	return d.normalSpeed
}
