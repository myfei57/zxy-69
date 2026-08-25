package truck

func (t *Truck) Unload(amount float64) {
	t.Vent.Pressurize(amount)
}
