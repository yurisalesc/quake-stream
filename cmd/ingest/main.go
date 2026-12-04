package main

import (
	"context"
	"log"

	"github.com/yurisalesc/quake-stream/internal/storage"
	"github.com/yurisalesc/quake-stream/internal/usgs"
)

func main() {
	ctx := context.Background()

	db, err := storage.Open("quakestream.db")
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()

	client := usgs.NewClient(usgs.DefaultFeedURL, nil)

	earthquakes, err := client.Fetch(ctx)
	if err != nil {
		log.Fatalf("Failed to fetch earthquakes: %v", err)
	}

	repository := storage.NewEarthquakeRepository(db)
	for _, earthquake := range earthquakes {
		if err := repository.Save(ctx, &earthquake); err != nil {
			log.Printf("Failed to save earthquake %s: %v", earthquake.USGSID, err)
		}
	}

	log.Printf("Successfully ingested %d earthquakes", len(earthquakes))
}
