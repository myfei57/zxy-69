package buffer

func (b *Bank) Isolate() {
	b.isolated = true
	b.sealed = true
}

func (b *Bank) Isolated() bool {
	return b.isolated && b.sealed
}
