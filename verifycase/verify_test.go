package verifycase

import (
	"testing"

	"hydrogenrefuel/internal/disp"
	"hydrogenrefuel/internal/queue"
)

func TestHyrNozzleSeatLatchRelease(t *testing.T) {
	q := queue.NewQueue()
	unit := disp.NewDispenser()
	if !unit.BeginFill("vehicle-A") {
		t.Fatalf("first fill must start")
	}
	q.Enqueue("vehicle-A")
	unit.GunReturn(q)
	if !unit.BeginFill("vehicle-B") {
		t.Fatalf("next fill must be allowed after the gun returns")
	}
}
