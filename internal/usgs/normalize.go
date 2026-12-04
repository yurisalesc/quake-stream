package usgs

import (
	"errors"
	"fmt"
	"time"

	"github.com/yurisalesc/quake-stream/internal/domain"
)

var ErrInvalidCoordinates = errors.New("Invalid earthquake coordinates")

func (f feature) toEarthquake() (domain.Earthquake, error) {
	coordinates := f.Geometry.Coordinates

	if len(coordinates) != 3 {
		return domain.Earthquake{}, fmt.Errorf(
			"%w: expected longitude, latitude and depth; got %d values",
			ErrInvalidCoordinates,
			len(coordinates),
		)
	}

	return domain.Earthquake{
		USGSID:      f.ID,
		OccurredAt:  time.UnixMilli(f.Properties.TimeMS),
		UpdatedAt:   time.UnixMilli(f.Properties.UpdatedMS),
		Magnitude:   f.Properties.Magnitude,
		Place:       f.Properties.Place,
		Longitude:   coordinates[0],
		Latitude:    coordinates[1],
		DepthKM:     coordinates[2],
		DetailURL:   f.Properties.DetailURL,
		TsunamiRisk: f.Properties.Tsunami > 0,
	}, nil
}
