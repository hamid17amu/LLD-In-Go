package models

type GateType int

const (
	Entry GateType = iota
	Exit
)

type GateBase struct {
	ID string
}

func (g *GateBase) GetID() string {
	return g.ID
}
