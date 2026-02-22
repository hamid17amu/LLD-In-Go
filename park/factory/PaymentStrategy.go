package factory

import (
	payment "park/Strategy/Payment"
	"park/models"
)

func GetPaymentStrategy(mode models.PaymentMode) payment.PaymentStrategy {
	switch mode {
	case models.CARD:
		return payment.CardPayment{}
	case models.UPI:
		return payment.UPIPayment{}
	case models.CASH:
		return payment.CashPayment{}
	}

	return nil
}
