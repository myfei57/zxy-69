package buffer

func (b *Bank) Isolate() {
	b.isolated = true
}

func (b *Bank) Isolated() bool {
	return b.isolated && b.sealed
}
