package service

import (
	"fmt"
	"sync"
	"time"

	pricing "park/Strategy/Pricing"
	"park/factory"
	"park/models"

	"github.com/google/uuid"
)

var (
	instance *ParkingLot
	once     sync.Once
)

type ParkingLot struct {
	floors          map[string]*models.ParkingFloor
	activeTickets   map[string]*models.Ticket
	pricingStrategy pricing.PricingStrategy
	mu              sync.RWMutex
}

func GetParkingLotInstance() *ParkingLot {
	once.Do(func() {
		instance = &ParkingLot{
			floors:          make(map[string]*models.ParkingFloor),
			activeTickets:   make(map[string]*models.Ticket),
			pricingStrategy: factory.GetPricingStrategy(models.TIME_BASED),
		}
	})
	return instance
}

func (p *ParkingLot) SetPricingStrategy(strategy pricing.PricingStrategy) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.pricingStrategy = strategy
}

func (p *ParkingLot) AddFloor(floor *models.ParkingFloor) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.floors[floor.ID] = floor
}

func (p *ParkingLot) ParkVehicle(vehicle models.Vehicle, entryTime time.Time) *models.Ticket {
	p.mu.RLock() // Reading floors is fine
	defer p.mu.RUnlock()

	for _, floor := range p.floors {
		spot := floor.FindAvailableSpot(vehicle.GetType())

		if spot != nil {
			ticketID := uuid.New().String()
			ticket := &models.Ticket{
				ID:            ticketID,
				EntryTime:     entryTime,
				Vehicle:       vehicle,
				FloorID:       floor.ID,
				SpotID:        spot.ID,
				PaymentStatus: models.PENDING,
			}

			// We need a write lock to update the activeTickets map
			p.mu.RUnlock()
			p.mu.Lock()
			p.activeTickets[ticketID] = ticket
			p.mu.Unlock()
			p.mu.RLock()

			fmt.Printf("Vehicle parked. Ticket: %s\n", ticketID)
			return ticket
		}
	}

	fmt.Printf("No spot available for vehicle type: %v\n", vehicle.GetType())
	return nil
}

func (p *ParkingLot) UnparkVehicle(ticketID string, exitTime time.Time, mode models.PaymentMode) {
	p.mu.Lock()
	defer p.mu.Unlock()

	ticket, exists := p.activeTickets[ticketID]
	if !exists {
		fmt.Println("Invalid ticket ID.")
		return
	}

	fee := p.pricingStrategy.CalculateFee(
		ticket.Vehicle.GetType(),
		ticket.EntryTime,
		exitTime,
	)

	strategy := factory.GetPaymentStrategy(mode)
	processor := NewPaymentProcessor(strategy)
	paid := processor.Pay(*ticket, fee)

	if !paid {
		fmt.Println("Vehicle cannot exit. Payment unsuccessful.")
		return
	}

	// spot.Vacate() is already atomic (using sync/atomic)
	floor := p.floors[ticket.FloorID]
	spot := floor.Spots[ticket.SpotID]
	spot.Vacate()

	delete(p.activeTickets, ticketID)
	fmt.Printf("Vehicle exited. Fee charged: ₹%.2f\n", fee)
}
