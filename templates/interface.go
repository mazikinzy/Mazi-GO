package main

import "fmt"

type Vehicle interface {
	Engine() string
	ProdYear() int
}

type Car struct {
	Name  string
	Model string
	Colour string
}

type Truck struct {
	Name  string
	Model string
	Colour string
}


var BMW = Car{
		Name:  "BMW",
		Model: "i5",
		Colour: "Blue",
	}

var Lamborghini = Car {
		Name:  "Sesto Elemento",
		Model: "F-sport",
		Colour: "Red",
	}

func main() {

	BMW := Car{
		Name:  "BMW",
		Model: "i5",
		Colour: "Blue",
	}

	Lamborghini := Car{
		Name:  "Sesto Elemento",
		Model: "F-sport",
		Colour: "Red",
	}

	CarDetails(&BMW, &BMW)
	fmt.Println("")
	fmt.Println("-----------------------------------")
	fmt.Println("")
	CarDetails(&Lamborghini, &Lamborghini)

}

func CarDetails(c *Car, v Vehicle) {
	if *c == BMW {
		fmt.Println("This", c.Colour, c.Name, "with model", c.Model, "\nhas", v.Engine(), "and was produced in", v.ProdYear())
	} else if *c == Lamborghini {
		fmt.Println("This", c.Colour, c.Name, "with model", c.Model, "\nhas", v.Engine(), "and was produced in", v.ProdYear())
	}
}

func (c *Car) Engine() string {
	if *c == BMW {
		return "v-6 engine"
	} else {
		return "v-8 engine"
	}
}

func (c *Car) ProdYear() int {
	if *c == BMW {
		return 2015
	} else {
		return 2020
	}
}
