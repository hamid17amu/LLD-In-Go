package service

import (
	"fmt"
	models "proj/models"
)

type PIN struct {
	ATM *ATMMachine
}

func (pin PIN) InsertCard(card models.Card) {
	fmt.Printf("card is already entered")
}

func (pin PIN) Withdraw(amount int) {
	fmt.Printf("enter the pin first")
}

func (pin PIN) EnterPin(enteredPIN string) {
	if pin.ATM.BankService.Auth(pin.ATM.Card.CardID, enteredPIN) != nil {
		fmt.Println("WELCOME")
		pin.ATM.SetState(pin.ATM.HasPinState)
	} else {
		fmt.Println("Wrong Credentials")
	}
}

func (pin PIN) EjectCard() {
	pin.ATM.Card = nil
	pin.ATM.SetState(pin.ATM.IdleState)
}
