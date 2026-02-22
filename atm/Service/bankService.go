package service

import "proj/models"

type BankService struct {
	UserDB map[string]models.Account
}

func (bankService *BankService) Auth(cardID string, pin string) *models.Account {
	account, exists := bankService.UserDB[cardID]
	if !exists {
		return nil
	}

	if account.PIN == pin {
		return &account
	}

	return nil
}
