package models

type PricingStrategy uint8

const (
	TIME_BASED PricingStrategy = iota + 1
	EVENT_BASED
)
