package models

type VehicleType uint

const (
	CarType VehicleType = iota + 1
	BikeType
	TruckType
)

type Vehicle interface {
	GetNumber() string
	GetType() VehicleType
}

type VehicleBase struct {
	number      string
	vehicleType VehicleType
}

func NewVehicle(num string, vType VehicleType) VehicleBase {
	return VehicleBase{
		number:      num,
		vehicleType: vType,
	}
}

func (v VehicleBase) GetNumber() string {
	return v.number
}

func (v VehicleBase) GetType() VehicleType {
	return v.vehicleType
}
