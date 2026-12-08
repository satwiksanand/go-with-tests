package banking

import "testing"

const name string = "rahul"

func TestAccountCreation(t *testing.T) {
	bank := NewSBIBank()
	t.Run("Create an account with a new name", func(t *testing.T) {
		err := bank.CreateAccount(name)
		if err != nil {
			t.Errorf("Fail: %q", err)
		}
	})
	t.Run("Account creation should fail when the same name is used", func(t *testing.T) {
		err := bank.CreateAccount(name)
		if err == nil {
			t.Errorf("Fail: Account creation should have failed")
		}
	})
}

func TestDeposit(t *testing.T) {
	bank := NewSBIBank()
	t.Run("Create an account with a new name", func(t *testing.T) {
		err := bank.CreateAccount(name)
		if err != nil {
			t.Errorf("Fail: %q", err)
		}
	})
	t.Run("Deposit money", func(t *testing.T) {
		err := bank.Deposit(name, NewIndianCurrency(100, 0))
		if err != nil {
			t.Error(err)
		}
	})
}

func TestWithdraw(t *testing.T) {
	bank := NewSBIBank()
	t.Run("Create an account with a new name", func(t *testing.T) {
		err := bank.CreateAccount(name)
		if err != nil {
			t.Errorf("Fail: %q", err)
		}
	})
	t.Run("Withdraw money", func(t *testing.T) {
		err := bank.Withdraw(name, NewIndianCurrency(50, 0))
		if err != nil {
			t.Error(err)
		}
	})
}
