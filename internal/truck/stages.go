package truck

type Stage int

const (
	StageConnected Stage = iota
	StageUnloading
	StageVenting
	StageDisconnecting
	StageDisconnected
)

var stageNames = map[Stage]string{
	StageConnected:    "connected",
	StageUnloading:    "unloading",
	StageVenting:      "venting",
	StageDisconnecting: "disconnecting",
	StageDisconnected: "disconnected",
}

func (s Stage) String() string {
	if name, ok := stageNames[s]; ok {
		return name
	}
	return "unknown"
}

func (t *Truck) Stage() Stage {
	return t.stage
}

func (t *Truck) SetStage(stage Stage) {
	t.stage = stage
}

func (t *Truck) Advance(stage Stage) bool {
	if stage <= t.stage {
		return false
	}
	t.stage = stage
	return true
}
