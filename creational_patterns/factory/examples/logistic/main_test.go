package main

import "testing"

func TestLogisticByShip(t *testing.T) {
	logistic := &Logistic{}

	shippingTransport, err := logistic.GetTransport("ship")

	if err != nil {
		t.Error(err)
	}

	if shippingTransport == nil {
		t.Error("transport is nil")
	}

	if _, ok := shippingTransport.(*Ship); !ok {
		t.Error("transport is not a Ship")
	}

	if shippingTransport.Send() != "Ship send" {
		t.Error("send is not Truck send")
	}
}

func TestLogisticByTruck(t *testing.T) {
	logistic := &Logistic{}

	shippingTransport, err := logistic.GetTransport("truck")

	if err != nil {
		t.Error(err)
	}

	if shippingTransport == nil {
		t.Error("transport is nil")
	}

	if _, ok := shippingTransport.(*Truck); !ok {
		t.Error("transport is not a Ship")
	}

	if shippingTransport.Send() != "Truck send" {
		t.Error("send is not Truck send")
	}
}

func TestSendInvalidShippingMethod(t *testing.T) {
	logistic := &Logistic{}

	transportMethod, err := logistic.GetTransport("bike")

	if transportMethod != nil {
		t.Error("transportMethod should be nil")
	}

	if err.Error() != "unknown transport" {
		t.Error("invalid transport error")
	}
}
