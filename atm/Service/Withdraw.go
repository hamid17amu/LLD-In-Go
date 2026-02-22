package service

import (
	"fmt"
	models "proj/models"
)

type Withdraw struct {
	ATM *ATMMachine
}

func (withdraw Withdraw) InsertCard(card models.Card) {
	fmt.Printf("card is already entered")
}

func (withdraw Withdraw) Withdraw(amount int) {

	if amount > withdraw.ATM.CashInMachine {
		fmt.Println("Insufficient funds in ATM.")
		return
	}

	account := withdraw.ATM.BankService.UserDB[withdraw.ATM.Card.CardID]
	if amount > account.Balance {
		fmt.Println("Insufficient balance in ATM.")
		return
	}

	account.Balance -= amount
	withdraw.ATM.BankService.UserDB[withdraw.ATM.Card.CardID] = account

	fmt.Println("Successfully withdrawn the amount")

}

func (withdraw Withdraw) EnterPin(enteredWithdraw string) {
	fmt.Println("pin already entered")
}

func (withdraw Withdraw) EjectCard() {
	withdraw.ATM.Card = nil
	withdraw.ATM.SetState(withdraw.ATM.IdleState)
}
