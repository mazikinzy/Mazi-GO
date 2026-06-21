package main

import "fmt"

func main() {
	fmt.Println("Mazi Kinzy is the greatest")
	fmt.Println(mazi())

	poin := "Kingsley"

	fmt.Println(poin)
	pion(&poin)
	fmt.Println(poin)
}

func pion(p *string) {
	*p = "Mazi"
}

func mazi() string {
	mazikinzy := "The perfectionist"
	return mazikinzy
}