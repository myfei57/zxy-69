package leak

func (d *Detector) RecoverAfter(threshold *Threshold) bool {
	if d.active && !threshold.Triggered() {
		d.Clear()
		return true
	}
	return false
}
