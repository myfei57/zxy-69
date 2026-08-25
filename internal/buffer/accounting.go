package buffer

type Account struct {
	bank      *Bank
	delivered float64
}

func NewAccount(bank *Bank) *Account {
	return &Account{bank: bank}
}

func (a *Account) RecordDelivery(amount float64) {
	if amount < 0 {
		return
	}
	a.delivered += amount
}

func (a *Account) Delivered() float64 {
	return a.delivered
}

func (a *Account) Remaining() float64 {
	if a.bank == nil {
		return 0
	}
	remaining := a.bank.pressure - a.delivered
	if remaining < 0 {
		return 0
	}
	return remaining
}
