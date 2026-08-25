package leak

// Clear resets the leak alarm and releases the exhaust-fan interlock that
// Alarm latched on. Without this, the fan keeps running at the last alarm
// speed (full speed) after the cloud has already dispersed — so it must drop
// back to the configured normal speed and clear the latch here.
func (d *Detector) Clear() {
	d.active = false
	d.fan.SetLatch(false)
	d.fan.SetSpeed(d.normalSpeed)
}
