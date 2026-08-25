package verifycase

import (
	"testing"

	"hydrogenrefuel/internal/leak"
	"hydrogenrefuel/internal/vent"
)

func TestHyrLeakLatchRelease(t *testing.T) {
	fan := vent.NewFan()
	detector := leak.NewDetector(fan, 30)
	detector.Alarm()
	detector.Clear()
	if fan.Latch() {
		t.Fatalf("exhaust latch must clear after the leak alarm clears")
	}
	if fan.Speed() != 30 {
		t.Fatalf("fan must return to normal speed after the leak clears")
	}
}
