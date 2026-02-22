package service

import models "proj/models"

type ATMMachine struct {
	IdleState   models.ATMState
	PinState    models.ATMState
	HasPinState models.ATMState

	Card          *models.Card
	currentState  models.ATMState
	CashInMachine int
	BankService   BankService
}

func (atm *ATMMachine) SetState(state models.ATMState) {
	atm.currentState = state
}

func (atm *ATMMachine) InsertCard(card models.Card) {
	atm.currentState.InsertCard(card)
}

func (atm *ATMMachine) EnterPin(pin string) {
	atm.currentState.EnterPin(pin)
}
