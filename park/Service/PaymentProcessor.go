package service

import (
	"fmt"
	payment "park/Strategy/Payment"
	"park/models"
)

type PaymentProcessor struct {
	PaymentStrategy payment.PaymentStrategy
}

func (payment PaymentProcessor) Pay(ticket models.Ticket, amount float64) bool {
	success := payment.PaymentStrategy.ProcessPayment(ticket, amount)
	if success {
		ticket.PaymentStatus = models.SUCCESS
	} else {
		ticket.PaymentStatus = models.FAILED
		fmt.Println("Payment failed for ticket: " + ticket.ID)
	}

	return success
}

func NewPaymentProcessor(strategy payment.PaymentStrategy) PaymentProcessor {
	return PaymentProcessor{
		PaymentStrategy: strategy,
	}
}
