package storage

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/yurisalesc/quake-stream/internal/domain"
)

type EarthquakeRepository struct {
	db *sql.DB
}

func NewEarthquakeRepository(db *sql.DB) *EarthquakeRepository {
	return &EarthquakeRepository{db: db}
}

func (r *EarthquakeRepository) Save(ctx context.Context, earthquake *domain.Earthquake) error {
	const query = `
		INSERT INTO earthquakes (
			usgs_id,
			occurred_at,
			updated_at,
			magnitude,
			place,
			longitude,
			latitude,
			depth_km,
			detail_url,
			tsunami_risk
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(usgs_id) DO UPDATE SET
			occurred_at = excluded.occurred_at,
			updated_at = excluded.updated_at,
			magnitude = excluded.magnitude,
			place = excluded.place,
			longitude = excluded.longitude,
			latitude = excluded.latitude,
			depth_km = excluded.depth_km,
			detail_url = excluded.detail_url,
			tsunami_risk = excluded.tsunami_risk
		WHERE excluded.updated_at > earthquakes.updated_at
	`

	_, err := r.db.ExecContext(
		ctx,
		query,
		earthquake.USGSID,
		earthquake.OccurredAt.UnixMilli(),
		earthquake.UpdatedAt.UnixMilli(),
		earthquake.Magnitude,
		earthquake.Place,
		earthquake.Longitude,
		earthquake.Latitude,
		earthquake.DepthKM,
		earthquake.DetailURL,
		earthquake.TsunamiRisk,
	)

	if err != nil {
		return fmt.Errorf("Save earthquake %q: %w", earthquake.USGSID, err)
	}

	return nil
}

func (r *EarthquakeRepository) ListByMinMagnitude(
	ctx context.Context,
	minMagnitude float64,
) ([]domain.Earthquake, error) {
	return r.List(ctx, "", minMagnitude)
}

func (r *EarthquakeRepository) List(
	ctx context.Context,
	region string,
	minMagnitude float64,
) ([]domain.Earthquake, error) {
	const query = `
		SELECT
			usgs_id, occurred_at, updated_at, magnitude, place,
			longitude, latitude, depth_km, detail_url, tsunami_risk
		FROM earthquakes
		WHERE magnitude >= ?
			AND instr(lower(place), lower(?)) > 0
		ORDER BY occurred_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query, minMagnitude, region)
	if err != nil {
		return nil, fmt.Errorf("List earthquakes: %w", err)
	}
	defer rows.Close()

	earthquakes := make([]domain.Earthquake, 0)

	for rows.Next() {
		var earthquake domain.Earthquake
		var occurredAtMS, updatedAtMS int64

		err := rows.Scan(
			&earthquake.USGSID,
			&occurredAtMS,
			&updatedAtMS,
			&earthquake.Magnitude,
			&earthquake.Place,
			&earthquake.Longitude,
			&earthquake.Latitude,
			&earthquake.DepthKM,
			&earthquake.DetailURL,
			&earthquake.TsunamiRisk,
		)
		if err != nil {
			return nil, fmt.Errorf("Scan earthquake: %w", err)
		}

		earthquake.OccurredAt = time.UnixMilli(occurredAtMS).UTC()
		earthquake.UpdatedAt = time.UnixMilli(updatedAtMS).UTC()
		earthquakes = append(earthquakes, earthquake)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("Iterate earthquakes: %w", err)
	}

	return earthquakes, nil
}
