package models

type ParkingFloor struct {
	ID    string
	Spots map[string]*ParkingSpot
}

func NewParkingFloor(id string) *ParkingFloor {
	return &ParkingFloor{
		ID:    id,
		Spots: make(map[string]*ParkingSpot),
	}
}

func (pf *ParkingFloor) AddSpot(spot *ParkingSpot) {
	pf.Spots[spot.ID] = spot
}

func (pf *ParkingFloor) FindAvailableSpot(vehicleType VehicleType) *ParkingSpot {
	for _, spot := range pf.Spots {
		if spot.AllowedType == vehicleType && spot.TryOccupy() {
			return spot
		}
	}
	return nil
}
