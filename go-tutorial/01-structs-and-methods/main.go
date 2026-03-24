package main

import "fmt"

// === EXERCISE: Build a BankAccount ===
//
// You'll create a simple bank account with deposit, withdraw, and balance check.
// This is exactly the pattern used in every 6.824 lab — a struct with methods.

// TODO 1: Define a BankAccount struct with two fields:
//   - Owner  (string)
//   - balance (float64) — lowercase because it's private!
//
// type BankAccount struct {
//     ...
// }

// TODO 2: Write a method "Deposit" that adds money to the balance.
// Use a pointer receiver (*BankAccount) because we're changing data.
//
// func (a *BankAccount) Deposit(amount float64) {
//     ...
// }

// TODO 3: Write a method "Withdraw" that subtracts money.
// Return false if there's not enough money, true if successful.
//
// func (a *BankAccount) Withdraw(amount float64) bool {
//     ...
// }

// TODO 4: Write a method "Balance" that returns the current balance.
// Use a regular receiver (BankAccount) — we're only reading, not changing.
//
// func (a BankAccount) Balance() float64 {
//     ...
// }

// TODO 5: Write a method "String" that returns a nice description.
// Example: "Alice's account: $150.00"
// Hint: use fmt.Sprintf("%.2f", amount) to format money
//
// func (a BankAccount) String() string {
//     ...
// }

func main() {
	// Uncomment these lines after completing the TODOs:

	// account := BankAccount{Owner: "Alice"}
	// account.Deposit(100.0)
	// account.Deposit(50.0)
	// fmt.Println(account.String())          // "Alice's account: $150.00"
	// fmt.Println("Balance:", account.Balance()) // 150
	//
	// ok := account.Withdraw(30.0)
	// fmt.Println("Withdraw 30:", ok)         // true
	// fmt.Println("Balance:", account.Balance()) // 120
	//
	// ok = account.Withdraw(200.0)
	// fmt.Println("Withdraw 200:", ok)        // false (not enough money)
	// fmt.Println("Balance:", account.Balance()) // still 120

	fmt.Println("Complete the TODOs and uncomment the test code above!")
}
