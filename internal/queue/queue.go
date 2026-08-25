package queue

import "sync"

type Queue struct {
	mu            sync.Mutex
	slots         []string
	seats         map[string]bool
	confirmations []string
}

func NewQueue() *Queue {
	return &Queue{seats: make(map[string]bool)}
}

func (q *Queue) Enqueue(id string) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if !q.seats[id] {
		q.seats[id] = true
		q.slots = append(q.slots, id)
	}
}

func (q *Queue) Order() []string {
	q.mu.Lock()
	defer q.mu.Unlock()
	out := make([]string, len(q.slots))
	copy(out, q.slots)
	return out
}
