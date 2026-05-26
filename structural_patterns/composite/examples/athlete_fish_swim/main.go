// package main
//
//	func Swim() {
//		println("Swimming!")
//	}
//
// type Animal struct{}
//
//	func (r *Animal) Eat() {
//		println("Eating")
//	}
//
//	type Shark struct {
//		Animal
//		Swim func()
//	}
//
//	type CompositeSwimmerA struct {
//		MyAthlete Athlete
//		MySwim    *func()
//	}
//
//	func main() {
//		//localSwim := Swim
//		//swimmer := CompositeSwimmerA{
//		//	MySwim: &localSwim,
//		//}
//		//swimmer.MyAthlete.Train()
//		//(*swimmer.MySwim)()
//
//		fish := Shark{
//			Swim: Swim,
//		}
//		fish.Eat()
//		fish.Swim()
//	}
package main

type Swimmer interface {
	Swim()
}
type Trainer interface {
	Train()
}
type SwimmerImplementor struct{}

func (s *SwimmerImplementor) Swim() {
	println("Swimming!")
}

type Athlete struct{}

func (a *Athlete) Train() {
	println("Training")
}

type CompositeSwimmerB struct {
	Athlete
	Swimmer
}

func main() {
	swimmer := CompositeSwimmerB{
		Athlete{},
		&SwimmerImplementor{},
	}
	swimmer.Train()
	swimmer.Swim()
}
