package main

import (
	"log"
	"net/http"
)

func main() {
	initDB()

	http.HandleFunc("/signup", signupHandler)
	http.HandleFunc("/login", loginHandler)
	http.HandleFunc("/trades", tradesHandler)

	log.Println("Server running on :8080")
	http.ListenAndServe(":8080", nil)
}