package encapsulation

import (
	"fmt"
)

type DoctorStrange struct {
	Name  string // Can be accessed outside the package
	power string // Cannot be accessed outside the package
}

func (ds *DoctorStrange) Fly() {
	// Implementation of flying ability
	fmt.Printf("I am %s and I can fly using my Cloak of Levitation!\n", ds.Name)
}

func (ds *DoctorStrange) Fire() {
	// Implementation of fire power
	fmt.Printf("I am %s and I can cast fire spells!\n", ds.Name)
}

func (ds *DoctorStrange) GetPower() string {
	return ds.power
}

func (ds *DoctorStrange) SetPower(p string) {
	ds.power = p
}
