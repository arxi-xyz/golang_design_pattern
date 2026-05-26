package main

type GuiFactory interface {
	createButton() Button
	createCheckbox() Checkbox
}

type Button interface {
	paint()
}

type Checkbox interface {
	paint()
}

func NewApplication(factory GuiFactory) *Application {
	return &Application{
		Factory: factory,
	}
}

type Application struct {
	Button  Button
	Factory GuiFactory
}

func (a *Application) createUi() {
	a.Factory.createButton()
}

func (a *Application) paint() {
	a.Button.paint()
}

type ApplicationConfigurator struct {
	config string
}

func (a ApplicationConfigurator) init() GuiFactory {
	if a.config == "mac" {
		return MacFactory{}
	} else {
		return WinFactory{}
	}
}

func NewApplicationConfigurator(Config string) *ApplicationConfigurator {
	return &ApplicationConfigurator{
		config: Config,
	}
}

func main() {
	NewApplicationConfigurator("").init().createCheckbox().paint()
}
