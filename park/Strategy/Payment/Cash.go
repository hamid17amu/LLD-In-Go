package payment

import (
	"fmt"
	"park/models"
)

type CashPayment struct{}

func (cash CashPayment) ProcessPayment(ticket models.Ticket, amount float64) bool {
	fmt.Println("Paid ₹%d for ticket %s via Cash.", amount, ticket.ID)
	return true
}
