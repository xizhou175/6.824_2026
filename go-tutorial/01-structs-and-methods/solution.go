// +build ignore

package main

import "fmt"

type BankAccount struct {
	Owner   string
	balance float64
}

func (a *BankAccount) Deposit(amount float64) {
	a.balance += amount
}

func (a *BankAccount) Withdraw(amount float64) bool {
	if amount > a.balance {
		return false
	}
	a.balance -= amount
	return true
}

func (a BankAccount) Balance() float64 {
	return a.balance
}

func (a BankAccount) String() string {
	return fmt.Sprintf("%s's account: $%.2f", a.Owner, a.balance)
}

func main() {
	account := BankAccount{Owner: "Alice"}
	account.Deposit(100.0)
	account.Deposit(50.0)
	fmt.Println(account.String())
	fmt.Println("Balance:", account.Balance())

	ok := account.Withdraw(30.0)
	fmt.Println("Withdraw 30:", ok)
	fmt.Println("Balance:", account.Balance())

	ok = account.Withdraw(200.0)
	fmt.Println("Withdraw 200:", ok)
	fmt.Println("Balance:", account.Balance())
}
