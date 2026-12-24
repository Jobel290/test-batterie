package main

import (
	"fmt"
)

type Batterie struct {
	capaciteMax float64
	charge      float64
	tension     float64
	temperature float64
	temps       int
}

func Simulateur(consommation float64, m *Batterie) {
	m.charge -= consommation
	m.temps++
	m.tension -= 0.1
	m.temperature += 0.5
}

func main() {
	batterie := Batterie{5000, 3500, 12, 25, 0}
	fmt.Printf("%v C, %v V, %v c, %v s\n", batterie.charge, batterie.tension, batterie.temperature, batterie.temps)
	for i := 0; i < 5; i++ {
		Simulateur(250, &batterie)
	}
	fmt.Printf("%v C, %v V, %v c, %v s\n", batterie.charge, batterie.tension, batterie.temperature, batterie.temps)
}
