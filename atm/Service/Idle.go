package service

import (
	"fmt"
	models "proj/models"
)

type Idle struct {
	ATM *ATMMachine
}

func (idle *Idle) InsertCard(card models.Card) {
	fmt.Printf("card entered successfully")

	idle.ATM.Card = &card
	idle.ATM.SetState(idle.ATM.PinState)
}

func (idle Idle) Withdraw(amount int) {
	fmt.Printf("insert a card first")
}

func (idle Idle) EnterPin(pin string) {
	fmt.Printf("insert a card first")
}

func (idle Idle) EjectCard() {
	fmt.Printf("insert a card first")
}
