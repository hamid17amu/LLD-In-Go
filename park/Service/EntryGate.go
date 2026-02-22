package service

import (
	"park/models"
	"time"
)

type EntryGate struct {
	models.GateBase
}

func NewEntryGate(id string) *EntryGate {
	return &EntryGate{
		GateBase: models.GateBase{ID: id},
	}
}

func (e *EntryGate) GetType() models.GateType {
	return models.Entry
}

func (e *EntryGate) ParkVehicle(v models.Vehicle, entryTime time.Time) *models.Ticket {
	return GetParkingLotInstance().ParkVehicle(v, entryTime)
}
