package banking

import (
	"errors"
)

var (
	ErrAccNotFound      = errors.New("Account Not Found")
	ErrAccAlreadyExists = errors.New("Account already exists")
)

// account number is randomly generated, the name of the customers has to be unique.

type Bank interface {
	CreateAccount(string) (string, bool)
}

type Account struct {
	customerName string
	balance      float64
}

type SBIBank struct {
	accounts map[string]Account
}

func NewSBIBank() *SBIBank {
	return &SBIBank{
		accounts: make(map[string]Account),
	}
}

func (s *SBIBank) CreateAccount(name string) (string, bool) {
	_, ok := s.accounts[name]
	if ok {
		return "Account already exists", false
	}
	acc := Account{name, 0.0}
	s.accounts[name] = acc
	return "Account Created", true
}
