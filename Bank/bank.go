package bank

import (
	"errors"
	"math"
)

type Transaction struct {
	Kind   string
	Amount int64
}

type BankAccount struct {
	balance      int64
	Transactions []Transaction
}

func (a *BankAccount) Deposit(amount int64) error {
	if amount <= 0 {
		return errors.New("deposit must be positive")
	}
	if amount > math.MaxInt64-a.balance {
		return errors.New("balance limit exceeded")
	}
	a.balance += amount
	a.Transactions = append(a.Transactions, Transaction{Kind: "Deposit", Amount: amount})
	return nil
}

func (a *BankAccount) Withdraw(amount int64) error {
	if amount <= 0 {
		return errors.New("withdrawal must be positive")
	}
	if amount > a.balance {
		return errors.New("insufficient funds")
	}
	a.balance -= amount
	a.Transactions = append(a.Transactions, Transaction{Kind: "Withdrawal", Amount: amount})
	return nil
}

func (a *BankAccount) GetBalance() int64 { return a.balance }
