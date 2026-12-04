package main

import (
	"encoding/json"
	"log"
	"math"
	"net/http"
	"strconv"

	"github.com/yurisalesc/quake-stream/internal/storage"
)

type healthResponse struct {
	Status string `json:"status"`
}

func healthHandler(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	response := healthResponse{Status: "ok"}
	json.NewEncoder(w).Encode(response)
}

func earthquakesHandler(repository *storage.EarthquakeRepository) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		region := r.URL.Query().Get("region")
		minMagnitude := -math.MaxFloat64

		if value := r.URL.Query().Get("min_magnitude"); value != "" {
			parsed, err := strconv.ParseFloat(value, 64)
			if err != nil {
				http.Error(w, "Invalid min_magnitude parameter", http.StatusBadRequest)
				return
			}

			minMagnitude = parsed
		}

		earthquakes, err := repository.List(r.Context(), region, minMagnitude)
		if err != nil {
			log.Printf("Failed to list earthquakes: %v", err)
			http.Error(w, "Failed to list earthquakes", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(earthquakes); err != nil {
			log.Printf("Failed to encode earthquakes: %v", err)
			http.Error(w, "Failed to encode earthquakes", http.StatusInternalServerError)
			return
		}
	}
}

func main() {
	db, err := storage.Open("quakestream.db")
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer db.Close()

	repository := storage.NewEarthquakeRepository(db)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", healthHandler)
	mux.HandleFunc("GET /earthquakes", earthquakesHandler(repository))

	log.Println("QuakeStream API listening on :8080")

	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
