package storage

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

const schema = `
CREATE TABLE IF NOT EXISTS earthquakes (
	usgs_id TEXT PRIMARY KEY,
	occurred_at INTEGER NOT NULL,
	updated_at INTEGER NOT NULL,
	magnitude REAL NOT NULL,
	place TEXT NOT NULL,
	longitude REAL NOT NULL,
	latitude REAL NOT NULL,
	depth_km REAL NOT NULL,
	detail_url TEXT NOT NULL,
	tsunami_risk INTEGER NOT NULL CHECK (tsunami_risk IN (0, 1))
);

CREATE INDEX IF NOT EXISTS idx_earthquakes_magnitude
	ON earthquakes (magnitude);

CREATE INDEX IF NOT EXISTS idx_earthquakes_occurred_at
	ON earthquakes (occurred_at);
`

func Open(databaseURL string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", databaseURL)
	if err != nil {
		return nil, fmt.Errorf("Open database: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("Ping database: %w", err)
	}

	if _, err := db.Exec(schema); err != nil {
		return nil, fmt.Errorf("Initialize schema: %w", err)
	}

	return db, nil
}
