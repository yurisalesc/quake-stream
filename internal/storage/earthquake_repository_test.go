package storage

import (
	"context"
	"testing"
	"time"

	"github.com/yurisalesc/quake-stream/internal/domain"
)

func TestEarthquakeRepositorySaveUpdatesExistingEvent(t *testing.T) {
	db, err := Open(":memory:")
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	defer db.Close()

	repository := NewEarthquakeRepository(db)
	ctx := context.Background()

	event := domain.Earthquake{
		USGSID:     "us7000example",
		OccurredAt: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
		UpdatedAt:  time.Date(2025, 1, 1, 0, 1, 0, 0, time.UTC),
		Magnitude:  4.7,
		Place:      "Sample City",
		Longitude:  -122.4194,
		Latitude:   37.7749,
		DepthKM:    8.2,
		DetailURL:  "https://example.com/event",
	}

	if err := repository.Save(ctx, &event); err != nil {
		t.Fatalf("1º Save() error = %v", err)
	}

	event.Magnitude = 4.9
	event.UpdatedAt = event.UpdatedAt.Add(time.Minute)

	if err := repository.Save(ctx, &event); err != nil {
		t.Fatalf("2º Save() error = %v", err)
	}

	var count int
	if err := db.QueryRowContext(
		ctx,
		`SELECT COUNT(*) FROM earthquakes WHERE usgs_id = ?`,
		event.USGSID,
	).Scan(&count); err != nil {
		t.Fatalf("QueryRowContext() error = %v", err)
	}

	if count != 1 {
		t.Errorf("Expected 1 row record, got %d", count)
	}

	var magnitude float64
	var updatedAt int64

	err = db.QueryRowContext(
		ctx,
		`SELECT magnitude, updated_at FROM earthquakes WHERE usgs_id = ?`,
		event.USGSID,
	).Scan(&magnitude, &updatedAt)
	if err != nil {
		t.Fatalf("QueryRowContext() error = %v", err)
	}

	if magnitude != event.Magnitude {
		t.Errorf("Expected magnitude %f, got %f", event.Magnitude, magnitude)
	}

	if updatedAt != event.UpdatedAt.UnixMilli() {
		t.Errorf("Expected updated_at %d, got %d", event.UpdatedAt.UnixMilli(), updatedAt)
	}
}

func TestEarthquakeRepositorySaveIgnoresOlderEvent(t *testing.T) {
	db, err := Open(":memory:")
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	defer db.Close()

	repository := NewEarthquakeRepository(db)
	ctx := context.Background()

	event := domain.Earthquake{
		USGSID:     "us7000example",
		OccurredAt: time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC),
		UpdatedAt:  time.Date(2025, 1, 1, 0, 2, 0, 0, time.UTC),
		Magnitude:  4.9,
	}

	if err := repository.Save(ctx, &event); err != nil {
		t.Fatalf("Save() newer event = %v", err)
	}

	olderEvent := event
	olderEvent.UpdatedAt = event.UpdatedAt.Add(-time.Minute)
	olderEvent.Magnitude = 4.7

	if err := repository.Save(ctx, &olderEvent); err != nil {
		t.Fatalf("Save() older event = %v", err)
	}

	var magnitude float64
	err = db.QueryRowContext(
		ctx,
		`SELECT magnitude FROM earthquakes WHERE usgs_id = ?`,
		event.USGSID,
	).Scan(&magnitude)
	if err != nil {
		t.Fatalf("QueryRowContext() error = %v", err)
	}

	if magnitude != event.Magnitude {
		t.Errorf("Expected magnitude %f from the newer event, got %f", event.Magnitude, magnitude)
	}
}

func TestEarthquakeRepositoryListByMinMagnitude(t *testing.T) {
	db, err := Open(":memory:")
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	defer db.Close()

	repository := NewEarthquakeRepository(db)
	ctx := context.Background()

	baseTime := time.Date(2025, 1, 1, 12, 0, 0, 0, time.UTC)

	events := []domain.Earthquake{
		{
			USGSID:     "us12812example",
			OccurredAt: baseTime,
			UpdatedAt:  baseTime,
			Magnitude:  2.5,
			Place:      "California",
		},
		{
			USGSID:     "us30340example",
			OccurredAt: baseTime.Add(time.Hour),
			UpdatedAt:  baseTime.Add(time.Hour),
			Magnitude:  4.0,
			Place:      "Alaska",
		},
		{
			USGSID:      "us23243example",
			OccurredAt:  baseTime.Add(2 * time.Hour),
			UpdatedAt:   baseTime.Add(2 * time.Hour),
			Magnitude:   5.1,
			Place:       "Japan",
			Longitude:   140.5,
			Latitude:    36.2,
			DepthKM:     10.0,
			DetailURL:   "https://example.com/newer",
			TsunamiRisk: true,
		},
	}

	for _, event := range events {
		if err := repository.Save(ctx, &event); err != nil {
			t.Fatalf("Save(%q) error = %v", event.USGSID, err)
		}
	}

	got, err := repository.ListByMinMagnitude(ctx, 4.0)
	if err != nil {
		t.Fatalf("ListByMinMagnitude() error = %v", err)
	}

	if len(got) != 2 {
		t.Fatalf("ListByMinMagnitude() returned %d events; want 2", len(got))
	}

	if got[0].USGSID != "us23243example" || got[1].USGSID != "us30340example" {
		t.Errorf("ListByMinMagnitude() returned events in unexpected order: %+v", got)
	}

	newer := got[0]

	if !newer.OccurredAt.Equal(events[2].OccurredAt) {
		t.Errorf("OccurredAt = %v; want %v", newer.OccurredAt, events[2].OccurredAt)
	}

	if newer.Place != "Japan" || newer.Longitude != 140.5 || !newer.TsunamiRisk {
		t.Errorf("Unexpected fields in newer event: %+v", newer)
	}
}

func TestEarthquakeRepositoryListFiltersByRegionAndMagnitude(t *testing.T) {
	db, err := Open(":memory:")
	if err != nil {
		t.Fatalf("Open() error = %v", err)
	}
	defer db.Close()

	repository := NewEarthquakeRepository(db)
	ctx := context.Background()

	baseTime := time.Date(2025, 1, 1, 12, 0, 0, 0, time.UTC)

	events := []domain.Earthquake{
		{
			USGSID:     "us12812example",
			OccurredAt: baseTime,
			UpdatedAt:  baseTime,
			Magnitude:  2.5,
			Place:      "California",
		},
		{
			USGSID:     "us30340example",
			OccurredAt: baseTime.Add(time.Hour),
			UpdatedAt:  baseTime.Add(time.Hour),
			Magnitude:  4.0,
			Place:      "Alaska",
		},
		{
			USGSID:      "us23243example",
			OccurredAt:  baseTime.Add(2 * time.Hour),
			UpdatedAt:   baseTime.Add(2 * time.Hour),
			Magnitude:   5.1,
			Place:       "Japan",
			Longitude:   140.5,
			Latitude:    36.2,
			DepthKM:     10.0,
			DetailURL:   "https://example.com/newer",
			TsunamiRisk: true,
		},
	}

	for _, event := range events {
		if err := repository.Save(ctx, &event); err != nil {
			t.Fatalf("Save(%q) error = %v", event.USGSID, err)
		}
	}

	got, err := repository.List(ctx, "Japan", 5.1)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if len(got) != 1 {
		t.Fatalf("List() returned %d events; want 1", len(got))
	}

	if got[0].USGSID != "us23243example" {
		t.Errorf("USGSID = %q; want %q", got[0].USGSID, "us23243example")
	}

	empty, err := repository.List(ctx, "Cabobó do Norte", 3.0)
	if err != nil {
		t.Fatalf("List() with no matches error = %v", err)
	}

	if len(empty) != 0 {
		t.Errorf("List() with no matches returned %d events; want 0", len(empty))
	}
}
