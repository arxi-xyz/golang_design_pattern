package main

import (
	"errors"
	"fmt"
	"io"
)

type Printer interface {
	PrintMessage(string) error
}

type PrinterImpl1 struct {
}

func (p *PrinterImpl1) PrintMessage(msg string) error {
	fmt.Printf("%s\n", msg)
	return nil
}

type PrinterImpl2 struct {
	Writer io.Writer
}

func (p *PrinterImpl2) PrintMessage(msg string) error {
	if p.Writer == nil {
		return errors.New("You need to pass an io.Writer to PrinterAPI2")
	}
	fmt.Fprintf(p.Writer, "%s", msg)
	return nil
}

type NormalPrinter struct {
	Msg     string
	Printer Printer
}

func (c *NormalPrinter) Print() error {
	c.Printer.PrintMessage(c.Msg)
	return nil
}

type PacktPrinter struct {
	Msg     string
	Printer Printer
}

func (c *PacktPrinter) Print() error {
	c.Printer.PrintMessage(fmt.Sprintf("Message from Packt: %s", c.Msg))
	return nil
}
