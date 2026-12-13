package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

type Vehicle struct {
	Plate   string  `json:"plate"`
	Make    string  `json:"make"`
	Model   string  `json:"model"`
	Mileage float64 `json:"mileage"`
}

var vehicles = []Vehicle{
	{Plate: "CAB-1234", Make: "Toyota", Model: "Aqua", Mileage: 85000},
	{Plate: "KA-5678", Make: "Suzuki", Model: "Alto", Mileage: 42000},
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "vehicle-service is running 🚗")
}

func vehiclesHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(vehicles)
}

func main() {
	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/vehicles", vehiclesHandler)

	log.Println("vehicle-service listening on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
