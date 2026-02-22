package main

import (
	service "park/Service"
	"park/factory"
	"park/models"
	"park/utils"
	"sync"
	"time"
)

func main() {

	parkingLot := service.GetParkingLotInstance()
	entryGate := service.NewEntryGate("EG1")
	exitGate := service.NewExitGate("EX1")

	parkingLot.SetPricingStrategy(factory.GetPricingStrategy(models.EVENT_BASED))

	floor1 := models.NewParkingFloor("Floor1")
	floor1.AddSpot(models.NewParkingSpot("F1S1", models.BikeType))
	floor1.AddSpot(models.NewParkingSpot("F1S2", models.CarType))
	floor1.AddSpot(models.NewParkingSpot("F1S3", models.TruckType))
	floor1.AddSpot(models.NewParkingSpot("F1S4", models.CarType))
	parkingLot.AddFloor(floor1)

	bike1, _ := factory.CreateVehicle("KA01AB1234", models.BikeType)
	bike2, _ := factory.CreateVehicle("KA01AB5678", models.BikeType)
	entryTime, _ := utils.DateTimeParser("21 May 7:30 AM 2025")

	var wg sync.WaitGroup

	wg.Add(2)

	go func() {
		defer wg.Done()
		ticket := entryGate.ParkVehicle(bike1, entryTime)
		time.Sleep(2 * time.Second)
		exitGate.UnparkVehicle(ticket.ID, entryTime.Add(2*time.Second), models.UPI)
	}()

	go func() {
		defer wg.Done()
		time.Sleep(2 * time.Second)
		ticket := entryGate.ParkVehicle(bike2, entryTime.Add(2*time.Second))
		time.Sleep(1 * time.Second)
		exitGate.UnparkVehicle(ticket.ID, entryTime.Add(1*time.Second), models.UPI)
	}()

	wg.Wait()
}
