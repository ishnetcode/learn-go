package main // every executable Go program lives in package main

import (
	"fmt"
	"errors"
	) // fmt gives us functions for printing to the console

// type ... struct defines a new struct type: a grouping of named fields.
// Account has two fields: Owner (a string) and Balance (a float64).
// Capitalized field names are exported (visible outside this package).
type Account struct {
	Owner   string
	Balance float64
}

// (a *Account) is the receiver: it attaches Deposit to Account, making Deposit
// a method you call as acc.Deposit(...). The receiver is a pointer (*Account),
// so Deposit can modify the original Account instead of a copy.
func (a *Account) Deposit(amount float64) {
	a.Balance += amount // dereference the pointer implicitly and add amount to Balance
}

func (a Account) Withdraw(amount float64) error {
	if a.Balance < amount {
		return errors.New("insufficient funds")
	}

	a.Balance -= amount
	return nil
}

// main is the entry point: Go runs this function automatically when the program starts.
func main() {
	// create an Account value using a struct literal, setting Owner and Balance by name
	acc := Account{Owner: "Ana", Balance: 100}

	// call the Deposit method on acc; Go automatically takes acc's address (&acc)
	// to match Deposit's pointer receiver
	acc.Deposit(50)

	if err := acc.Withdraw(500); err != nil {
		fmt.Println("Error:", err)
	}

	if err := acc.Withdraw(30); err != nil {
		fmt.Println("Error:", err)
	}

	if err := acc.Withdraw(50); err != nil {
		fmt.Println("Error:", err)
	}

	fmt.Println(acc.Balance) // print the updated balance (150) to the console
}
