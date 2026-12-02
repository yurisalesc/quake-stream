package usgs

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCLientFetch(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("Method = %s; Want GET", r.Method)
		}

		w.Header().Set("Content-Type", "application/json")

		fmt.Fprint(w, `{
			"features": [
				{
					"id": "us7000example",
					"properties": {
						"mag": 4.7,
						"place": "12 km NE of Sample City",
						"time": 1735689600000,
						"updated": 1735689660000,
						"url": "https://example.com/event",
						"tsunami": 0
					},
					"geometry": {
						"coordinates": [-122.4194, 37.7749, 8.2]
					}
				}
			]
		}`)
	}))
	defer server.Close()

	client := NewClient(server.URL, server.Client())

	earthquakes, err := client.Fetch(context.Background())
	if err != nil {
		t.Fatalf("Fetch() returned an unexpected error: %v", err)
	}

	if len(earthquakes) != 1 {
		t.Fatalf("len(earthquakes) = %d; want 1", len(earthquakes))
	}

	if earthquakes[0].USGSID != "us7000example" {
		t.Errorf("USGSID = %q; want %q", earthquakes[0].USGSID, "us7000example")
	}
}
