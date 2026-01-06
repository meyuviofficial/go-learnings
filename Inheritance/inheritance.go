package inheritance

import (
	"fmt"
)

type Thor struct {
	Name string
}

func (t *Thor) Fly() {
	// Implementation of flying ability
	fmt.Printf("I am %s and I can fly using my Mjolnir!\n", t.Name)
}

func (t *Thor) Fire() {
	// Implementation of fire power
	fmt.Printf("I am %s and I can summon lightning!\n", t.Name)
}

type CaptainAmerica struct {
	Name string
	Thor // Embedding Thor to inherit its methods and fields
}

func (ca *CaptainAmerica) Fly() {
	fmt.Printf("%s cannot fly on his own, but with Thor's help:  ", ca.Name)
	ca.Thor.Fly()
}

func (ca *CaptainAmerica) Fire() {
	fmt.Printf("%s cannot summon lightning, but with Thor's help: ", ca.Name)
	ca.Thor.Fire()
}
