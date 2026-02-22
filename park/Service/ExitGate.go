package service

import (
	"park/models"
	"time"
)

type ExitGate struct {
	models.GateBase
}

func NewExitGate(id string) *ExitGate {
	return &ExitGate{
		GateBase: models.GateBase{ID: id},
	}
}

func (e *ExitGate) GetType() models.GateType {
	return models.Entry
}

func (e *ExitGate) UnparkVehicle(ticketID string, exitTime time.Time, mode models.PaymentMode) {
	GetParkingLotInstance().UnparkVehicle(ticketID, exitTime, mode)
}
