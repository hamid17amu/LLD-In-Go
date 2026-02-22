package pricing

import (
	"park/models"
	"time"
)

type PricingStrategy interface {
	CalculateFee(VehicleType models.VehicleType, entryTime time.Time, exitTime time.Time) float64
}
