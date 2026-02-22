package pricing

import (
	"math"
	"park/models"
	"time"
)

type EventBasedPricing struct {
	hourlyRates map[models.VehicleType]float64
}

func NewEventBasedPricing() *EventBasedPricing {
	return &EventBasedPricing{
		hourlyRates: map[models.VehicleType]float64{
			models.CarType:   50.0,
			models.BikeType:  30.0,
			models.TruckType: 70.0,
		},
	}
}

func (e *EventBasedPricing) CalculateFee(vType models.VehicleType, entryTime time.Time, exitTime time.Time) float64 {
	duration := exitTime.Sub(entryTime)
	hours := math.Ceil(duration.Hours())

	rate := e.hourlyRates[vType]
	return rate * hours
}
