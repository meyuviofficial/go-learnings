package abstraction

import (
	"fmt"
)

// SuperHero
type IronMan struct {
	Name string
}

func (im *IronMan) Call() {
	fmt.Printf("Hello, I'm %s\n", im.Name)
}

func (im *IronMan) Fly() {
	fmt.Printf("I am %s and I can fly!\n", im.Name)
}

func (im *IronMan) Fire() {
	fmt.Printf("I am %s and I can fly!\n", im.Name)
}
