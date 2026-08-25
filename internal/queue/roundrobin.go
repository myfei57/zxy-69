package queue

func (q *Queue) RoundRobin(bays int) string {
	if bays <= 0 {
		return ""
	}
	head, ok := q.Head()
	if !ok {
		return ""
	}
	index := q.Position(head)
	if index < 0 {
		return ""
	}
	return string(rune('A' + index%bays))
}
