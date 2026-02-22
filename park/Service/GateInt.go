package service

import "park/models"

type Gate interface {
	GetID() string
	GetType() models.GateType
}
