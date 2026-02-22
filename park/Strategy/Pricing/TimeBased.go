package pricing

import (
	"math"
	"park/models"
	"time"
)

type TimeBasedPricing struct {
	peakStart int
	peakEnd   int
}

func NewTimeBasedPricing() *TimeBasedPricing {
	return &TimeBasedPricing{
		peakStart: 8,
		peakEnd:   17,
	}
}

func (t *TimeBasedPricing) isPeak(hour int) bool {
	return hour >= t.peakStart && hour < t.peakEnd
}

func (t *TimeBasedPricing) CalculateFee(vType models.VehicleType, entryTime time.Time, exitTime time.Time) float64 {
	if exitTime.Before(entryTime) {
		return 0.0
	}

	duration := exitTime.Sub(entryTime)
	totalHours := int(math.Ceil(duration.Hours()))

	peakHours := 0
	nonPeakHours := 0

	cursor := entryTime.Truncate(time.Hour)

	for i := 0; i < totalHours; i++ {
		if t.isPeak(cursor.Hour()) {
			peakHours++
		} else {
			nonPeakHours++
		}
		cursor = cursor.Add(time.Hour)
	}

	peakRate, nonPeakRate := t.getRates(vType)
	return float64(peakHours)*peakRate + float64(nonPeakHours)*nonPeakRate
}

func (t *TimeBasedPricing) getRates(vType models.VehicleType) (float64, float64) {
	switch vType {
	case models.CarType:
		return 30.0, 20.0
	case models.BikeType:
		return 15.0, 10.0
	case models.TruckType:
		return 50.0, 30.0
	default:
		return 0.0, 0.0
	}
}
