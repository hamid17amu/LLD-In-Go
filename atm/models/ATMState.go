package models

type ATMState interface {
	InsertCard(card Card)
	EjectCard()
	EnterPin(pin string)
	Withdraw(amount int)
}
