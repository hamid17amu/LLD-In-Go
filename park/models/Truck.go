package models

type Truck struct {
	VehicleBase
}

func NewTruck(number string) *Truck {
	return &Truck{
		VehicleBase: VehicleBase{
			number:      number,
			vehicleType: TruckType,
		},
	}
}
