package main

import (
	"fmt"

	inheritance "github.com/meyuviofficial/golearnings/Inheritance"
	abs "github.com/meyuviofficial/golearnings/abstraction"
	enc "github.com/meyuviofficial/golearnings/encapsulation"
	. "github.com/meyuviofficial/golearnings/interfaces"
	poly "github.com/meyuviofficial/golearnings/polymorphism"
)

func main() {
	fmt.Printf("################################## \n \n")
	fmt.Printf("############ ABSTRACTION ######### \n")

	var im SuperHero = &abs.IronMan{Name: "Tony Stark"} // assigning IronMan to super hero type! Later it can be changed to SuperMan too!
	im.Fly()
	im.Fire()

	fmt.Printf("################################## \n \n")
	fmt.Printf("########### POLYMORPHISM ######### \n")

	// SuperMan and Batman both implement SuperHero interface
	// Same function CallSuperHero can take both types
	poly.CallSuperHero(&poly.SuperMan{Name: "Clark Kent"})
	poly.CallSuperHero(&poly.Batman{Name: "Bruce Wayne"})

	fmt.Printf("################################## \n")
	fmt.Printf("############ ENCAPSULATION ######### \n")

	var ds *enc.DoctorStrange = &enc.DoctorStrange{Name: "Stephen Strange"} // power is private, cannot be set here
	ds.SetPower("Magic")
	fmt.Printf("Doctor Strange's power is: %s\n", ds.GetPower()) // Can be accessed via getter
	ds.Fly()
	ds.Fire()

	fmt.Printf("################################## \n")
	fmt.Printf("############# INHERITANCE ########### \n")
	// Inheritance is not directly supported in Go, but can be achieved via struct embedding.
	var thor inheritance.Thor = inheritance.Thor{Name: "Thor Odinson"}
	thor.Fly()
	thor.Fire()

	var capAmerica inheritance.CaptainAmerica = inheritance.CaptainAmerica{
		Name: "Steve Rogers",
		Thor: thor,
	}
	capAmerica.Fly()
	capAmerica.Fire()
}
