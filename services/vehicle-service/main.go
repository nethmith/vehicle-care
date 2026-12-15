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

func listVehicles(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(vehicles)
}

func createVehicle(w http.ResponseWriter, r *http.Request) {
	var v Vehicle
	err := json.NewDecoder(r.Body).Decode(&v)
	if err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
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
}

func getVehicle(w http.ResponseWriter, r *http.Request) {
	plate := r.PathValue("plate")
	for _, v := range vehicles {
		if v.Plate == plate {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(v)
			return
		}
	}
	http.Error(w, "vehicle not found", http.StatusNotFound)
}

func deleteVehicle(w http.ResponseWriter, r *http.Request) {
	plate := r.PathValue("plate")
	for i, v := range vehicles {
		if v.Plate == plate {
			vehicles = append(vehicles[:i], vehicles[i+1:]...)
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}
	http.Error(w, "vehicle not found", http.StatusNotFound)
}

func main() {
	http.HandleFunc("GET /health", healthHandler)
	http.HandleFunc("GET /vehicles", listVehicles)
	http.HandleFunc("POST /vehicles", createVehicle)
	http.HandleFunc("GET /vehicles/{plate}", getVehicle)
	http.HandleFunc("DELETE /vehicles/{plate}", deleteVehicle)

	log.Println("vehicle-service listening on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
