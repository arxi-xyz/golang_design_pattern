package main

type PaymentGateway interface {
	Pay(amount float64) error
}
