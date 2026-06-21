package main

import "fmt"

type Family struct {
	FamilyName string
	FirstBorn  string
	SecondBorn string
	ThirdBorn  string
	LastBorn   string
}

func main() {

	ade := []string {
		"Blessing",
		"Adedayo",
	}

	ade = append(ade, "Adepoju")
	slice := ade[0:1]

	fmt.Println(ade)
		fmt.Println(slice)

	var kinz Kinzy

	kinz.MazName: "Kingsley"
	fmt.println("Mazi is:" kinz)
}