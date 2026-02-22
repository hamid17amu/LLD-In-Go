package models

type Bike struct {
	VehicleBase
}

func NewBike(number string) *Bike {
	return &Bike{
		VehicleBase: VehicleBase{
			number:      number,
			vehicleType: BikeType,
		},
	}
}
