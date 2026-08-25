package disp

type Transaction struct {
	Vehicle   string
	Profile   *Profile
	Delivered float64
}

func NewTransaction(vehicle string, profile *Profile) Transaction {
	return Transaction{Vehicle: vehicle, Profile: profile}
}

func (t *Transaction) Record(amount float64) {
	if amount < 0 {
		return
	}
	t.Delivered += amount
}

func (t *Transaction) Ratio() float64 {
	if t.Profile == nil || t.Profile.Total() <= 0 {
		return 0
	}
	ratio := t.Delivered / t.Profile.Total()
	if ratio > 1 {
		return 1
	}
	return ratio
}
