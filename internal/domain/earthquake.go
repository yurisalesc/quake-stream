package domain

import "time"

type Earthquake struct {
	USGSID      string
	OccurredAt  time.Time
	UpdatedAt   time.Time
	Magnitude   float64
	Place       string
	Longitude   float64
	Latitude    float64
	DepthKM     float64
	DetailURL   string
	TsunamiRisk bool
}
