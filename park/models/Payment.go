package models

type PaymentMode uint

const (
	UPI PaymentMode = iota + 1
	CASH
	CARD
)

type PaymentStatus uint

const (
	PENDING PaymentStatus = iota + 1
	SUCCESS
	FAILED
)
