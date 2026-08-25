package queue

func (q *Queue) Release(id string) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for i, slot := range q.slots {
		if slot == id {
			q.slots = append(q.slots[:i], q.slots[i+1:]...)
			delete(q.seats, id)
			return
		}
	}
}
