package banking

import "testing"

func TestAccountCreation(t *testing.T) {
	bank := NewSBIBank()
	_, ok := bank.CreateAccount("satwik")
	if !ok {
		t.Errorf("Account Should have been Created")
	}
	_, ok = bank.CreateAccount("satwik")
	if ok {
		t.Errorf("Account should not have been created")
	}
}
