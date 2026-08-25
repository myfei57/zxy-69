package queue

func (q *Queue) Contains(id string) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.seats[id]
}

func (q *Queue) Position(id string) int {
	q.mu.Lock()
	defer q.mu.Unlock()
	for i, slot := range q.slots {
		if slot == id {
			return i
		}
	}
	return -1
}
