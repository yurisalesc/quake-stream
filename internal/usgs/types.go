package usgs

type feed struct {
	Features []feature `json:"features"`
}

type feature struct {
	ID         string     `json:"id"`
	Properties properties `json:"properties"`
	Geometry   geometry   `json:"geometry"`
}

type properties struct {
	Magnitude float64 `json:"mag"`
	Place     string  `json:"place"`
	TimeMS    int64   `json:"time"`
	UpdatedMS int64   `json:"updated"`
	DetailURL string  `json:"url"`
	Tsunami   int     `json:"tsunami"`
}

type geometry struct {
	Coordinates []float64 `json:"coordinates"`
}
