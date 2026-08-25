package queue

func (q *Queue) Confirm(id string) int {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.confirmations = append(q.confirmations, id)
	for i, slot := range q.slots {
		if slot == id {
			return i
		}
	}
	return -1
}

func (q *Queue) Confirmations() []string {
	q.mu.Lock()
	defer q.mu.Unlock()
	out := make([]string, len(q.confirmations))
	copy(out, q.confirmations)
	return out
}
