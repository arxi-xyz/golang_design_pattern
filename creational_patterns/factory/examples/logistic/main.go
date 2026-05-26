package main

import (
	"errors"
)

type TransportWay string

const (
	SHIP  TransportWay = "ship"
	TRUCK TransportWay = "truck"
)

type Logistic struct {
}

func (l *Logistic) GetTransport(transport TransportWay) (Transport, error) {
	switch transport {
	case SHIP:
		return &Ship{}, nil
	case TRUCK:
		return &Truck{}, nil
	}

	return nil, errors.New("unknown transport")
}

type Transport interface {
	Send() string
}

type Ship struct {
}

func (s *Ship) Send() string {
	return "Ship send"
}

type Truck struct {
}

func (t *Truck) Send() string {
	return "Truck send"
}
