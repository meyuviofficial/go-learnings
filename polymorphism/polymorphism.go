package polymorphism

import (
	"fmt"

	. "github.com/meyuviofficial/golearnings/interfaces"
)

type SuperMan struct {
	Name string
}

func (s *SuperMan) Call() {
	fmt.Printf("Hello, I'm %s!\n", s.Name)
}

func (s *SuperMan) Fly() {
	fmt.Printf("I'm %s and I can fly!\n", s.Name)
}

func (s *SuperMan) Fire() {
	fmt.Printf("I'm %s and I can burn you! \n", s.Name)
}

type Batman struct {
	Name string
}

func (b *Batman) Fly() {
	fmt.Printf("I'm %s and I can't fly :|\n", b.Name)
}

func (b *Batman) Fire() {
	fmt.Printf("I'm %s but I can fire you! \n", b.Name)
}

func CallSuperHero(sh SuperHero) {
	sh.Fly()
	sh.Fire()
}
