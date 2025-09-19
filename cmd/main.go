package main

import (
	"log"
	"net/http"
	_ "net/http/pprof"
	"optimization-api/handlers"
)

func main() {
	http.HandleFunc("/add", handlers.AddHandler)
	log.Fatal(http.ListenAndServe(":8080", nil))
}
