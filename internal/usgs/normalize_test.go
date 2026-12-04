package usgs

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestFeatureToEarthquake(t *testing.T) {
	input := feature{
		ID: "us7000example",
		Properties: properties{
			Magnitude: 5.2,
			Place:     "100km S of Example City",
			TimeMS:    1620000000000,
			UpdatedMS: 1620003600000,
			DetailURL: "https://example.com/earthquake/us7000example",
			Tsunami:   1,
		},
		Geometry: geometry{
			Coordinates: []float64{-120.123, 35.456, 10.0},
		},
	}

	got, err := input.toEarthquake()
	if err != nil {
		t.Fatalf("toEarthquake() returned an unexpected error: %v", err)
	}

	if got.USGSID != input.ID {
		t.Errorf("USGSID: got %s, want %s", got.USGSID, input.ID)
	}

	if !got.OccurredAt.Equal(time.UnixMilli(input.Properties.TimeMS)) {
		t.Errorf("OccurredAt: got %v, want %v", got.OccurredAt, time.UnixMilli(input.Properties.TimeMS))
	}

	if got.UpdatedAt != time.UnixMilli(input.Properties.UpdatedMS) {
		t.Errorf("UpdatedAt: got %v, want %v", got.UpdatedAt, time.UnixMilli(input.Properties.UpdatedMS))
	}

	if got.Longitude != input.Geometry.Coordinates[0] || got.Latitude != input.Geometry.Coordinates[1] || got.DepthKM != input.Geometry.Coordinates[2] {
		t.Errorf("Coordinates: got (%f, %f, %f), want (%f, %f, %f)",
			got.Longitude, got.Latitude, got.DepthKM,
			input.Geometry.Coordinates[0], input.Geometry.Coordinates[1], input.Geometry.Coordinates[2])
	}

	if !got.TsunamiRisk {
		t.Errorf("TsunamiRisk: got %v, want true", got.TsunamiRisk)
	}

	if got.DetailURL != input.Properties.DetailURL {
		t.Errorf("DetailURL: got %s, want %s", got.DetailURL, input.Properties.DetailURL)
	}

	if got.Magnitude != input.Properties.Magnitude {
		t.Errorf("Magnitude: got %f, want %f", got.Magnitude, input.Properties.Magnitude)
	}

	if got.Place != input.Properties.Place {
		t.Errorf("Place: got %s, want %s", got.Place, input.Properties.Place)
	}
}

func TestFeatureToEarthquakeRejectsIncompleteCoordinates(t *testing.T) {
	input := feature{
		Geometry: geometry{
			Coordinates: []float64{-120.123, 35.456}, // Missing depth
		},
	}

	_, err := input.toEarthquake()

	if !errors.Is(err, ErrInvalidCoordinates) {
		t.Fatalf("error = %v; want ErrInvalidCoordinates", err)
	}
}

func TestParse(t *testing.T) {
	input := `{
		"features": [
			{
				"id": "us7000example",
				"properties": {
					"mag": 5.2,
					"place": "100km S of Example City",
					"time": 1620000000000,
					"updated": 1620003600000,
					"url": "https://example.com/earthquake/us7000example",
					"tsunami": 0
				},
				"geometry": {
					"coordinates": [-120.123, 35.456, 10.0]
				}
			}
		]
	}`

	earthquakes, err := Parse(strings.NewReader(input))
	if err != nil {
		t.Fatalf("Parse() returned an unexpected error: %v", err)
	}

	if len(earthquakes) != 1 {
		t.Fatalf("Parse() returned %d earthquakes; want 1", len(earthquakes))
	}

	if earthquakes[0].USGSID != "us7000example" {
		t.Errorf("USGSID: got %s, want %s", earthquakes[0].USGSID, "us7000example")
	}

	if earthquakes[0].Magnitude != 5.2 {
		t.Errorf("Magnitude: got %f, want %f", earthquakes[0].Magnitude, 5.2)
	}
}
