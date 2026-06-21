package main

import (
	"fmt"
	"html/template"
	"net/http"
)

type Kinzy struct {
	MazName string
	MazSurname string
}

var portnum = ":4000"

func Home(w http.ResponseWriter, r *http.Request) {
	Templates(w, "base.html")
	//fmt.Fprintf(w, "This is bakobet homepage")
}

func Portfolio(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Here's my portfolio briefing")
}

func Templates(w http.ResponseWriter, tmpl string) {
	tempFiles, _ := template.ParseFiles("./templates/" + tmpl)
	err := tempFiles.Execute(w, nil)
	if err != nil {
		fmt.Println("Error parsing template", err)
	}
}

func main() {

	http.HandleFunc("/", Home)
	http.HandleFunc("/portfolio", Portfolio)

	fmt.Println("Starting and listening on port", portnum)

	_ = http.ListenAndServe(portnum, nil)

}
