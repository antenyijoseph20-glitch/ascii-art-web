package main

import (
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/", home)

	http.Handle(
		"/static/",
		http.StripPrefix(
			"/static/",
			http.FileServer(http.Dir("static")),
		),
	)

	log.Println("Server running on :8080")
	http.ListenAndServe(":8080", nil)
}