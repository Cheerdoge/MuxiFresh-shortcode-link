package main

import (
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("/api", AddNewCodeHandler)
	http.HandleFunc("/apilist", GetAllCodeHandler)
	http.HandleFunc("/api-delete", DeleteCodeHandler)
	http.HandleFunc("/api-update", UpdateCodeHandler)
	http.HandleFunc("/{code}", HttpRedirectHandler)

	log.Println("Server is running on port 8080...")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal("Server failed to start: ", err)
	}
}
