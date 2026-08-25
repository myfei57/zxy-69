package verifycase

import (
	"sync"
	"testing"

	"hydrogenrefuel/internal/queue"
)

func TestHyrConcurrentQueueConfirm(t *testing.T) {
	q := queue.NewQueue()
	q.Enqueue("A")
	q.Enqueue("B")
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			q.Confirm("A")
		}()
		go func() {
			defer wg.Done()
			q.Confirm("B")
		}()
	}
	wg.Wait()
}
