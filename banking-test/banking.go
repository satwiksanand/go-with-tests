package banking

import "errors"

var (
	ErrAccountNotFound      = errors.New("account not found")
	ErrAccountAlreadyExists = errors.New("account already exists")
	ErrInsufficientFunds    = errors.New("insufficient funds")
	ErrInvalidAmount        = errors.New("invalid amount")
)

type Currency interface {
	TotalPaise() int64
	Add(amount Currency) error
	Substract(amount Currency) error
}

type IndianCurrency struct {
	rupee int64
	paise int64
}

func NewIndianCurrency(rupee, paise int64) *IndianCurrency {
	c := &IndianCurrency{rupee: rupee, paise: paise}
	c.adjust()
	return c
}

func (i *IndianCurrency) adjust() {
	tot := i.rupee*100 + i.paise
	i.rupee = tot / 100
	i.paise = tot % 100
}

func (i *IndianCurrency) TotalPaise() int64 {
	return i.rupee*100 + i.paise
}

func (i *IndianCurrency) Add(amount Currency) error {
	if amount == nil || amount.TotalPaise() <= 0 {
		return ErrInvalidAmount
	}
	i.paise += amount.TotalPaise()
	i.adjust()
	return nil
}

func (i *IndianCurrency) Substract(amount Currency) error {
	if amount == nil || amount.TotalPaise() <= 0 || i.TotalPaise() < amount.TotalPaise() {
		return ErrInvalidAmount
	}
	i.paise -= amount.TotalPaise()
	i.adjust()
	return nil
}

type Account struct {
	customerName string
	balance      Currency
}

type SBIBank struct {
	accounts map[string]*Account // Pointer to Account so updates are clean
}

func NewSBIBank() *SBIBank {
	return &SBIBank{
		accounts: make(map[string]*Account),
	}
}

func (s *SBIBank) CreateAccount(name string) error {
	if _, ok := s.accounts[name]; ok {
		return ErrAccountAlreadyExists
	}
	s.accounts[name] = &Account{
		customerName: name,
		balance:      NewIndianCurrency(0, 0),
	}
	return nil
}

func (s *SBIBank) Deposit(name string, amount Currency) error {
	acc, ok := s.accounts[name]
	if !ok {
		return ErrAccountNotFound
	}
	return acc.balance.Add(amount)
}

func (s *SBIBank) Withdraw(name string, amount Currency) error {
	acc, ok := s.accounts[name]
	if !ok {
		return ErrAccountNotFound
	} else if amount == nil {
		return ErrInvalidAmount
	} else if amount.TotalPaise() > acc.balance.TotalPaise() {
		return ErrInsufficientFunds
	}
	acc.balance.Substract(amount)
	return nil
}
