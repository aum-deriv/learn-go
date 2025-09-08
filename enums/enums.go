package main

import (
	"fmt"
)

type TransactionsStatus int

// enum

const (
	pending TransactionsStatus = iota
	in_review
	confirmed
)

var stateNames = map[TransactionsStatus]string{
	pending:   "pending",
	in_review: "in_review",
	confirmed: "confirmed",
}

func (t TransactionsStatus) String() string {
	return stateNames[t]
}

func StateMachine(t *TransactionsStatus) {
	switch *t {
	case pending:
		*t = in_review
		break
	case in_review:
		*t = confirmed
		break
	}
}

func main() {
	tx := pending
	fmt.Println("Transaction Status:", tx.String())
	StateMachine(&tx)
	fmt.Println("Running state machine")
	fmt.Println("Transaction Status:", tx.String())
	StateMachine(&tx)
	fmt.Println("Running state machine")
	fmt.Println("Transaction Status:", tx.String())
}
