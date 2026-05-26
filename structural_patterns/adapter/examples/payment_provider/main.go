package main

import "payment_provider/drivers"

func main() {
	checkout(drivers.NewZarinPal())
}

func checkout(gateway PaymentGateway) {
	_ = gateway.Pay(1000)
}
