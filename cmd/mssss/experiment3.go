package main

import (
	"fmt"
	"maziapp/portfolior"
	"net/http"
)


func Homepage(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "This is my portfolio homepage")
}

func About(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Welcome to the about page. Click the below link to read about me")
}

func main() {
	http.HandleFunc("/", Homepage)
	http.HandleFunc("/about", About)

	prtf := portfolior.Folio

	http.HandleFunc("/portfolio", Portfolio_page)


	http.ListenAndServe(":8080", nil)
}

func Portfolio_page(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, prtf.Portfolio_msgs)
	}