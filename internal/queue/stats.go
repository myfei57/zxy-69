package queue

type Stats struct {
	Size          int
	Confirmations int
	Head          string
}

func (q *Queue) Stats() Stats {
	q.mu.Lock()
	defer q.mu.Unlock()
	head := ""
	if len(q.slots) > 0 {
		head = q.slots[0]
	}
	return Stats{Size: len(q.slots), Confirmations: len(q.confirmations), Head: head}
}
