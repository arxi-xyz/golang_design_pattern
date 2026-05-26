package vehicle_builder

type BuildProcess interface {
	SetWheels() BuildProcess
	SetSeats() BuildProcess
	SetStructure() BuildProcess
	GetVehicle() VehicleProduct
}

type ManufacturingDirector struct {
	Builder BuildProcess
}

func (f *ManufacturingDirector) Construct() {
	f.Builder.SetWheels().SetStructure().SetSeats()
}
func (f *ManufacturingDirector) SetBuilder(b BuildProcess) {
	f.Builder = b
}

type VehicleProduct struct {
	Wheels    int
	Seats     int
	Structure string
}
