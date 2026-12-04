package domain

import "time"

type Earthquake struct {
	USGSID      string    `json:"usgs_id"`
	OccurredAt  time.Time `json:"occurred_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	Magnitude   float64   `json:"magnitude"`
	Place       string    `json:"place"`
	Longitude   float64   `json:"longitude"`
	Latitude    float64   `json:"latitude"`
	DepthKM     float64   `json:"depth_km"`
	DetailURL   string    `json:"detail_url"`
	TsunamiRisk bool      `json:"tsunami_risk"`
}
