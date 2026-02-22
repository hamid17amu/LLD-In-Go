package payment

import (
	"fmt"
	"park/models"
)

type CardPayment struct{}

func (card CardPayment) ProcessPayment(ticket models.Ticket, amount float64) bool {
	fmt.Println("Paid ₹%d for ticket %s via UPI.", amount, ticket.ID)
	return true
}
