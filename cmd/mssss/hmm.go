package main

import "fmt"

func main() {
	
	mazi := "Adedayo"

	switch mazi {
	case "Ogochukwu":
		fmt.Println("Mazi is now set to:", mazi)
	
	case "Kingsley":
		fmt.Println("Mazi is now set to:", mazi)
	default:
		fmt.Println("Mazi is still", mazi)
	}

	var mis string
	mis = "sassy"

	mis2 := make(map[string]int)

	mis2[mis] = 1993

	fmt.Println("Variable =", mis, "map use =", mis2[mis])
}
