package payment

import "park/models"

type PaymentStrategy interface {
	ProcessPayment(ticket models.Ticket, amount float64) bool
}
