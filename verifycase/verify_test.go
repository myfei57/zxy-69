package verifycase

import (
	"testing"

	"hydrogenrefuel/internal/buffer"
	"hydrogenrefuel/internal/comp"
	"hydrogenrefuel/internal/vent"
)

func TestHyrStopIsolateOrder(t *testing.T) {
	bank := buffer.NewBank("bank-01", 900)
	outlet := vent.NewSetpoint()
	unit := comp.NewCompressor(outlet)
	if err := unit.StopFlow(bank); err == nil {
		t.Fatalf("expected stop to be blocked before the bank is isolated")
	}
	bank.Isolate()
	if err := unit.StopFlow(bank); err != nil {
		t.Fatalf("expected stop after isolation: %v", err)
	}
}
