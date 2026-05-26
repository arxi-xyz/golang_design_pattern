package main

import "fmt"

type WinFactory struct{}

func (WinFactory) createButton() Button {
	return &WinButton{}
}
func (WinFactory) createCheckbox() Checkbox {
	return &WinCheckbox{}
}

type WinButton struct {
}

func (*WinButton) paint() {
	fmt.Println("Button win")
}

type WinCheckbox struct {
}

func (*WinCheckbox) paint() {
	fmt.Println("Checkbox win")
}
