package payment

import (
	"fmt"
	"park/models"
)

type UPIPayment struct{}

func (upi UPIPayment) ProcessPayment(ticket models.Ticket, amount float64) bool {
	fmt.Println("Paid ₹%d for ticket %s via UPI.", amount, ticket.ID)
	return true
}
