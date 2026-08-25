package verifycase

import (
	"sync"
	"testing"

	"hydrogenrefuel/internal/vent"
)

func TestHyrConcurrentPressureSetpoint(t *testing.T) {
	setpoint := vent.NewSetpoint()
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				setpoint.Set(float64(j))
			}
		}()
		go func() {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				setpoint.Set(float64(1000 - j))
			}
		}()
	}
	wg.Wait()
	_ = setpoint.Get()
}
