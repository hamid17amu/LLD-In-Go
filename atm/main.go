package main

import (
	service "proj/Service"
	"proj/models"
)

func main() {

	account := models.Account{
		CardID:  "abc",
		PIN:     "1234",
		Balance: 5000,
	}

	accountsMap := map[string]models.Account{
		account.CardID: account,
	}

	bankService := service.BankService{
		UserDB: accountsMap,
	}

	atmMachine := service.ATMMachine{
		BankService:   bankService,
		CashInMachine: 5000,
	}

	atmMachine.IdleState = &service.Idle{ATM: &atmMachine}
	atmMachine.PinState = &service.PIN{ATM: &atmMachine}
	atmMachine.HasPinState = &service.Withdraw{ATM: &atmMachine}

	atmMachine.SetState(atmMachine.IdleState)

	atmMachine.InsertCard(models.Card{
		CardID: "abc",
	})

	atmMachine.EnterPin("def")

}
