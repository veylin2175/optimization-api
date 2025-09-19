package main

import (
	"log"
	"net/http"
	"optimization-api/handlers"
)

func main() {
	http.HandleFunc("/add", handlers.AddHandler)
	log.Fatal(http.ListenAndServe(":8080", nil))
}
