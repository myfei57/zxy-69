package buffer

type Manifold struct {
	banks []*Bank
}

func NewManifold() *Manifold {
	return &Manifold{}
}

func (m *Manifold) Add(bank *Bank) {
	m.banks = append(m.banks, bank)
}

func (m *Manifold) Banks() []*Bank {
	out := make([]*Bank, len(m.banks))
	copy(out, m.banks)
	return out
}

func (m *Manifold) SelectTarget(targetPressure float64) *Bank {
	var best *Bank
	for _, bank := range m.banks {
		if bank.pressure >= bank.maxPressure {
			continue
		}
		if best == nil || bank.pressure < best.pressure {
			best = bank
		}
	}
	if best != nil && targetPressure > 0 {
		for _, bank := range m.banks {
			if bank.pressure < bank.maxPressure && bank.pressure >= targetPressure {
				return bank
			}
		}
	}
	return best
}

func (m *Manifold) TotalPressure() float64 {
	sum := 0.0
	for _, bank := range m.banks {
		sum += bank.pressure
	}
	return sum
}
