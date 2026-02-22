package factory

import (
	"fmt"
	"park/models"
)

func CreateVehicle(number string, vType models.VehicleType) (models.Vehicle, error) {
	switch vType {
	case models.CarType:
		return models.NewCar(number), nil
	case models.TruckType:
		return models.NewTruck(number), nil
	case models.BikeType:
		return models.NewBike(number), nil
	default:
		return nil, fmt.Errorf("invalid type")
	}
}
