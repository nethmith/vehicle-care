package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Vehicle struct {
	Plate   string  `json:"plate"`
	Make    string  `json:"make"`
	Model   string  `json:"model"`
	Mileage float64 `json:"mileage"`
}

type Server struct {
	db *pgxpool.Pool
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "vehicle-service is running 🚗")
}

func (s *Server) listVehicles(w http.ResponseWriter, r *http.Request) {
	rows, err := s.db.Query(r.Context(),
		"SELECT plate, make, model, mileage FROM vehicles ORDER BY plate")
	if err != nil {
		log.Println("list vehicles:", err)
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	list := []Vehicle{}
	for rows.Next() {
		var v Vehicle
		err := rows.Scan(&v.Plate, &v.Make, &v.Model, &v.Mileage)
		if err != nil {
			log.Println("scan vehicle:", err)
			http.Error(w, "database error", http.StatusInternalServerError)
			return
		}
		list = append(list, v)
	}
	if err := rows.Err(); err != nil {
		log.Println("rows:", err)
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(list)
}

func (s *Server) createVehicle(w http.ResponseWriter, r *http.Request) {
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

	_, err = s.db.Exec(r.Context(),
		"INSERT INTO vehicles (plate, make, model, mileage) VALUES ($1, $2, $3, $4)",
		v.Plate, v.Make, v.Model, v.Mileage)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			http.Error(w, "vehicle with this plate already exists", http.StatusConflict)
			return
		}
		log.Println("create vehicle:", err)
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(v)
}

func (s *Server) getVehicle(w http.ResponseWriter, r *http.Request) {
	plate := r.PathValue("plate")

	var v Vehicle
	err := s.db.QueryRow(r.Context(),
		"SELECT plate, make, model, mileage FROM vehicles WHERE plate = $1", plate).
		Scan(&v.Plate, &v.Make, &v.Model, &v.Mileage)
	if errors.Is(err, pgx.ErrNoRows) {
		http.Error(w, "vehicle not found", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Println("get vehicle:", err)
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func (s *Server) updateVehicle(w http.ResponseWriter, r *http.Request) {
	plate := r.PathValue("plate")

	var v Vehicle
	err := json.NewDecoder(r.Body).Decode(&v)
	if err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	if v.Plate != "" && v.Plate != plate {
		http.Error(w, "plate in body does not match the URL", http.StatusBadRequest)
		return
	}
	v.Plate = plate

	result, err := s.db.Exec(r.Context(),
		"UPDATE vehicles SET make = $2, model = $3, mileage = $4 WHERE plate = $1",
		v.Plate, v.Make, v.Model, v.Mileage)
	if err != nil {
		log.Println("update vehicle:", err)
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	if result.RowsAffected() == 0 {
		http.Error(w, "vehicle not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func (s *Server) deleteVehicle(w http.ResponseWriter, r *http.Request) {
	plate := r.PathValue("plate")

	result, err := s.db.Exec(r.Context(), "DELETE FROM vehicles WHERE plate = $1", plate)
	if err != nil {
		log.Println("delete vehicle:", err)
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	if result.RowsAffected() == 0 {
		http.Error(w, "vehicle not found", http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func main() {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://vehicle:vehicle_dev_pw@localhost:5433/vehiclecare"
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatal("cannot create connection pool: ", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatal("cannot reach database: ", err)
	}
	log.Println("connected to database")

	s := &Server{db: pool}

	http.HandleFunc("GET /health", healthHandler)
	http.HandleFunc("GET /vehicles", s.listVehicles)
	http.HandleFunc("POST /vehicles", s.createVehicle)
	http.HandleFunc("GET /vehicles/{plate}", s.getVehicle)
	http.HandleFunc("PUT /vehicles/{plate}", s.updateVehicle)
	http.HandleFunc("DELETE /vehicles/{plate}", s.deleteVehicle)
	http.HandleFunc("GET /vehicles/{plate}/documents", s.listDocuments)
	http.HandleFunc("POST /vehicles/{plate}/documents", s.createDocument)
	http.HandleFunc("GET /documents/expiring", s.expiringDocuments)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Println("vehicle-service listening on port " + port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
