package main

import (
	"fmt"
	"net/http"
)

var portnum = ":4000"


func Home(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "This is mazikinzy's homepage")
}

func Portfolio(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Here's my portfolio briefing")
}

func main() {

	http.HandleFunc("/", Home)
	http.HandleFunc("/portfolio", Portfolio)

	fmt.Println("Starting and listening on port", portnum)

	_ = http.ListenAndServe(portnum, nil)


}