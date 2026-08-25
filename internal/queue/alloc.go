package queue

type Allocation struct {
	ID  string
	Bay int
}

func (q *Queue) Allocate(bays int) Allocation {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.slots) == 0 || bays <= 0 {
		return Allocation{}
	}
	id := q.slots[0]
	return Allocation{ID: id, Bay: len(q.confirmations)%bays + 1}
}

func (q *Queue) Head() (string, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.slots) == 0 {
		return "", false
	}
	return q.slots[0], true
}
