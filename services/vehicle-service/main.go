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
	switch r.Method {
	case http.MethodGet:
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(vehicles)
	case http.MethodPost:
		var v Vehicle
		err := json.NewDecoder(r.Body).Decode(&v)
		if err != nil {
			http.Error(w, "invaild JSON", http.StatusBadRequest)
			return
		}
		if v.Plate == "" {
			http.Error(w, "plate is required", http.StatusBadRequest)
			return
		}
		vehicles = append(vehicles, v)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(v)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func main() {
	http.HandleFunc("/health", healthHandler)
	http.HandleFunc("/vehicles", vehiclesHandler)

	log.Println("vehicle-service listening on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
