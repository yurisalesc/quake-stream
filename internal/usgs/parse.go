package usgs

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/yurisalesc/quake-stream/internal/domain"
)

func Parse(reader io.Reader) ([]domain.Earthquake, error) {
	var rawFeed feed

	if err := json.NewDecoder(reader).Decode(&rawFeed); err != nil {
		return nil, fmt.Errorf("Decode USGS feed: %w", err)
	}

	earthquakes := make([]domain.Earthquake, 0, len(rawFeed.Features))

	for _, rawFeature := range rawFeed.Features {
		earthquake, err := rawFeature.toEarthquake()
		if err != nil {
			return nil, fmt.Errorf("Normalize earthquake %q: %w", rawFeature.ID, err)
		}

		earthquakes = append(earthquakes, earthquake)
	}

	return earthquakes, nil
}
