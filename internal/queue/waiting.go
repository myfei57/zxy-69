package queue

func (q *Queue) Waiting() []string {
	q.mu.Lock()
	defer q.mu.Unlock()
	out := make([]string, len(q.slots))
	copy(out, q.slots)
	return out
}

func (q *Queue) Size() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.slots)
}
