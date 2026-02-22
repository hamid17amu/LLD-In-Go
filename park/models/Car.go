package models

type Car struct {
	VehicleBase
}

func NewCar(number string) *Car {
	return &Car{
		VehicleBase: VehicleBase{
			number:      number,
			vehicleType: CarType,
		},
	}
}
