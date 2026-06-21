package main

import (
	//"database/sql"
	"fmt"
	//"log"
)

type User struct {
		Firstname string
		Lastname  string
		Age       int
	}

func main() {

	//_, err := sql.Open("pgx", "")
	//if err != nil {
	//	log.Fatal("Failed to connect to db %v\n", err)
	//}
	user1 := User {
		Firstname: "Kingsley",
		Age: 20,
		Lastname: "Orji",
	}

	fmt.Println(user1.Firstname, user1.Age)

	mazimap := map[int]string {
		1: "Adedayo",
		2: "Blessing",
	}
	fmt.Println(mazimap[1], mazimap[2])

	mazslice := []string {
		"Ogochukwu",
		"Ogonna",
		"Ogochukwumegbunam",
	}
	fmt.Println(mazslice[0:2])
	m := &mazslice
	fmt.Println(*m)

	fmt.Println(Manzey(&user1))
	fmt.Println(user1.Age)

	myslice := *&mazimap

	//myslice[2] = "Ajoke"
	fmt.Println(myslice[2])
	fmt.Println()

}

func Manzey (k *User) string {
	k.Age = 33
	return "Append success..."
}
