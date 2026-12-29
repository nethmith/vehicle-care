package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type Document struct {
	ID         int    `json:"id"`
	Plate      string `json:"plate"`
	DocType    string `json:"doc_type"`
	ExpiryDate string `json:"expiry_date"`
	DaysLeft   int    `json:"days_left"`
}

const documentColumns = "id, plate, doc_type, expiry_date, (expiry_date - CURRENT_DATE)"

// scanDocuments reads every row of a documents query into a slice.
func scanDocuments(rows pgx.Rows) ([]Document, error) {
	list := []Document{}
	for rows.Next() {
		var d Document
		var expiry time.Time
		err := rows.Scan(&d.ID, &d.Plate, &d.DocType, &expiry, &d.DaysLeft)
		if err != nil {
			return nil, err
		}
		d.ExpiryDate = expiry.Format("2006-01-02")
		list = append(list, d)
	}
	return list, rows.Err()
}

func (s *Server) listDocuments(w http.ResponseWriter, r *http.Request) {
	plate := r.PathValue("plate")

	rows, err := s.db.Query(r.Context(),
		"SELECT "+documentColumns+" FROM documents WHERE plate = $1 ORDER BY expiry_date", plate)
	if err != nil {
		log.Println("list documents:", err)
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	list, err := scanDocuments(rows)
	if err != nil {
		log.Println("scan documents:", err)
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(list)
}

func (s *Server) createDocument(w http.ResponseWriter, r *http.Request) {
	plate := r.PathValue("plate")

	var d Document
	err := json.NewDecoder(r.Body).Decode(&d)
	if err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}
	expiry, err := time.Parse("2006-01-02", d.ExpiryDate)
	if err != nil {
		http.Error(w, "expiry_date must look like 2027-03-31", http.StatusBadRequest)
		return
	}
	d.Plate = plate

	err = s.db.QueryRow(r.Context(),
		"INSERT INTO documents (plate, doc_type, expiry_date) VALUES ($1, $2, $3) RETURNING id, (expiry_date - CURRENT_DATE)",
		d.Plate, d.DocType, expiry).Scan(&d.ID, &d.DaysLeft)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			switch pgErr.Code {
			case "23503": // foreign key violation: no such vehicle
				http.Error(w, "vehicle not found", http.StatusNotFound)
				return
			case "23514": // check violation: bad doc_type
				http.Error(w, "doc_type must be revenue_license, insurance or emission_test", http.StatusBadRequest)
				return
			}
		}
		log.Println("create document:", err)
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(d)
}

func (s *Server) expiringDocuments(w http.ResponseWriter, r *http.Request) {
	days := 30
	if q := r.URL.Query().Get("days"); q != "" {
		n, err := strconv.Atoi(q)
		if err != nil || n < 0 {
			http.Error(w, "days must be a non-negative number", http.StatusBadRequest)
			return
		}
		days = n
	}

	rows, err := s.db.Query(r.Context(),
		"SELECT "+documentColumns+" FROM documents WHERE expiry_date <= CURRENT_DATE + $1::int ORDER BY expiry_date", days)
	if err != nil {
		log.Println("expiring documents:", err)
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	list, err := scanDocuments(rows)
	if err != nil {
		log.Println("scan documents:", err)
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(list)
}
