package truck

func (t *Truck) IsStage(stage Stage) bool {
	return t.stage == stage
}

func (t *Truck) NextStage() Stage {
	next := t.stage + 1
	if next > StageDisconnected {
		return StageDisconnected
	}
	return next
}
