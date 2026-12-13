package main

import (
	"fmt"
	"log"
	"net/http"
)

func healthHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "vehicle-service is running 🚗")
}

func main() {
	http.HandleFunc("/health", healthHandler)

	log.Println("vehicle-service listening on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
