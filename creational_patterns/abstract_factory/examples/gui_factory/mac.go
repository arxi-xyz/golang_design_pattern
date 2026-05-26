package main

import "fmt"

type MacFactory struct{}

func (MacFactory) createButton() Button {
	return &MacButton{}
}
func (MacFactory) createCheckbox() Checkbox {
	return &MacCheckbox{}
}

type MacButton struct{}

func (*MacButton) paint() {
	fmt.Println("Button mac")
}

type MacCheckbox struct{}

func (*MacCheckbox) paint() {
	fmt.Println("Checkbox mac")
}
