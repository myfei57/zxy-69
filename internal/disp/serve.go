package disp

import "hydrogenrefuel/internal/queue"

func (d *Dispenser) Serve(q *queue.Queue, id string) bool {
	return q.Confirm(id) >= 0
}
