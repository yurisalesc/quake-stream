package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/yurisalesc/quake-stream/internal/domain"
	"github.com/yurisalesc/quake-stream/internal/storage"
)

func TestEarthquakesHandler(t *testing.T) {
	db, err := storage.Open(":memory:")
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	defer db.Close()

	repository := storage.NewEarthquakeRepository(db)

	event := domain.Earthquake{
		USGSID:     "us-example",
		OccurredAt: time.Date(2025, 1, 1, 12, 0, 0, 0, time.UTC),
		UpdatedAt:  time.Date(2025, 1, 1, 12, 1, 0, 0, time.UTC),
		Magnitude:  4.5,
		Place:      "Anchorage, Alaska",
	}

	if err := repository.Save(context.Background(), &event); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	request := httptest.NewRequest(
		http.MethodGet,
		"/earthquakes?region=alaska&min_magnitude=4",
		nil,
	)
	response := httptest.NewRecorder()

	earthquakesHandler(repository)(response, request)

	if response.Code != http.StatusOK {
		t.Fatalf("Expected status code 200, got %d", response.Code)
	}

	var got []domain.Earthquake
	if err := json.NewDecoder(response.Body).Decode(&got); err != nil {
		t.Fatalf("Decode() error = %v", err)
	}

	if len(got) != 1 {
		t.Fatalf("Expected 1 earthquake, got %d", len(got))
	}

	if got[0].USGSID != event.USGSID {
		t.Errorf("Expected USGSID %s, got %s", event.USGSID, got[0].USGSID)
	}
}
