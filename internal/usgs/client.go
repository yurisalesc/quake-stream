package usgs

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/yurisalesc/quake-stream/internal/domain"
)

const DefaultFeedURL = "https://earthquake.usgs.gov/earthquakes/feed/v1.0/summary/all_hour.geojson"

type Client struct {
	feedURL    string
	httpClient *http.Client
}

func NewClient(feedURL string, httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = &http.Client{
			Timeout: 10 * time.Second,
		}
	}

	return &Client{
		feedURL:    feedURL,
		httpClient: httpClient,
	}
}

func (c *Client) Fetch(ctx context.Context) ([]domain.Earthquake, error) {
	request, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		c.feedURL,
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("Create USGS request: %w", err)
	}

	response, err := c.httpClient.Do(request)
	if err != nil {
		return nil, fmt.Errorf("Fetch USGS feed: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("Fetch USGS feed: unexpected status code %d", response.StatusCode)
	}

	earthquakes, err := Parse(response.Body)
	if err != nil {
		return nil, fmt.Errorf("Parse USGS feed: %w", err)
	}

	return earthquakes, nil
}
