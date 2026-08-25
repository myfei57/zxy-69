package verifycase

import (
	"testing"

	"hydrogenrefuel/internal/buffer"
	"hydrogenrefuel/internal/flow"
)

func TestHyrBufferBaselineFresh(t *testing.T) {
	bank := buffer.NewBank("bank-01", 900)
	bank.Recalibrate(500)
	got := flow.VolumeFromBaseline(bank.Baseline(), 20)
	want := 500 * (1 + 20*0.003)
	if got < want-0.001 || got > want+0.001 {
		t.Fatalf("volume must use the fresh baseline: got %v want %v", got, want)
	}
}
