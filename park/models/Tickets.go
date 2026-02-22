package models

import "time"

type Ticket struct {
	ID            string
	EntryTime     time.Time
	Vehicle       Vehicle
	FloorID       string
	SpotID        string
	PaymentStatus PaymentStatus
}
