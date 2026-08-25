package disp

func (d *Dispenser) Sequence(target float64, steps int) []float64 {
	if steps <= 0 {
		return nil
	}
	out := make([]float64, steps)
	for i := range out {
		out[i] = target * float64(i+1) / float64(steps)
	}
	return out
}
