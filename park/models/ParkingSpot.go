package models

import "sync/atomic"

type ParkingSpot struct {
	ID          string
	AllowedType VehicleType
	Occupied    int32
}

func NewParkingSpot(id string, allowedType VehicleType) *ParkingSpot {
	return &ParkingSpot{
		ID:          id,
		AllowedType: allowedType,
		Occupied:    0,
	}
}

func (p *ParkingSpot) TryOccupy() bool {
	return atomic.CompareAndSwapInt32(&p.Occupied, 0, 1)
}

func (p *ParkingSpot) Vacate() {
	atomic.StoreInt32(&p.Occupied, 0)
}

func (p *ParkingSpot) IsOccupied() bool {
	return atomic.LoadInt32(&p.Occupied) == 1
}
