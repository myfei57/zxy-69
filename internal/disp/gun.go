package disp

import "hydrogenrefuel/internal/queue"

type Nozzle struct {
	latched bool
	current string
}

func (d *Dispenser) BeginFill(id string) bool {
	if d.nozzle.latched {
		return false
	}
	d.nozzle.latched = true
	d.nozzle.current = id
	return true
}

func (d *Dispenser) GunReturn(q *queue.Queue) {
	if d.nozzle.current != "" && q != nil {
		q.Release(d.nozzle.current)
	}
	d.nozzle.current = ""
	d.nozzle.latched = false
}

func (d *Dispenser) Latched() bool {
	return d.nozzle.latched
}
