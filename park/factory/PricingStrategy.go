package factory

import (
	pricing "park/Strategy/Pricing"
	"park/models"
)

func GetPricingStrategy(pType models.PricingStrategy) pricing.PricingStrategy {
	switch pType {
	case models.TIME_BASED:
		return pricing.NewTimeBasedPricing()
	case models.EVENT_BASED:
		return pricing.NewEventBasedPricing()
	default:
		return pricing.NewTimeBasedPricing()
	}
}
