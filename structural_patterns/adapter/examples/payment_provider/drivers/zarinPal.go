package drivers

import "fmt"

type ZarinPal struct{}

func (z *ZarinPal) CreateTransaction(price int) bool {
	fmt.Println("Zarin Pal Transaction")
	return true
}

func NewZarinPal() *ZarinPalAdapter {
	return &ZarinPalAdapter{Client: &ZarinPal{}}
}

type ZarinPalAdapter struct {
	Client *ZarinPal
}

func (z *ZarinPalAdapter) Pay(amount float64) error {
	ok := z.Client.CreateTransaction(int(amount))

	if ok == false {
		return fmt.Errorf("failed to create transaction")
	}
	return nil
}
