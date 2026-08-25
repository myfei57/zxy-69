package queue

type Priority string

const (
	PriorityNormal Priority = "normal"
	PriorityExpress Priority = "express"
)

func PriorityRank(p Priority) int {
	if p == PriorityExpress {
		return 0
	}
	return 1
}

func (q *Queue) EnqueuePriority(id string, priority Priority) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.seats[id] {
		return
	}
	q.seats[id] = true
	insertAt := 0
	for insertAt < len(q.slots) {
		if PriorityRank(priority) < PriorityRank(PriorityNormal) {
			break
		}
		insertAt++
	}
	q.slots = append(q.slots, "")
	copy(q.slots[insertAt+1:], q.slots[insertAt:])
	q.slots[insertAt] = id
}
