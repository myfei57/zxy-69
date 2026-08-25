package truck

type Delivery struct {
	Source  string
	Volume  float64
	Rate    float64
	Venting bool
}

func (t *Truck) Plan(delivery Delivery) []Stage {
	stages := []Stage{StageConnected, StageUnloading}
	if delivery.Venting {
		stages = append(stages, StageVenting)
	}
	stages = append(stages, StageDisconnecting, StageDisconnected)
	return stages
}

func (t *Truck) Execute(stages []Stage) error {
	for _, stage := range stages {
		if stage == StageVenting {
			t.Vent.Release()
		}
		if stage == StageDisconnecting {
			if err := t.Disconnect(); err != nil {
				return err
			}
		}
		t.stage = stage
	}
	return nil
}

func (t *Truck) ReadyToDisconnect() bool {
	return t.Vent.Pressure() <= maxVentPressure
}
