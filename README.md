# QuakeStream

QuakeStream is a small earthquake data pipeline built with Go. It fetches real events from the USGS, normalizes them, stores them in SQLite, and exposes an HTTP API for querying them.

The project explores API integration, GeoJSON parsing, persistence, idempotency, and testing in Go.

## How it works

```text
USGS GeoJSON Feed
       ↓
HTTP client and parser
       ↓
Normalized events
       ↓
SQLite
       ↓
HTTP API
```

Ingestion runs manually through a command separate from the API. The selected feed contains events from the past hour, so each run collects only the window available at that time. Events may be missed if the command is not run frequently enough.

## Technologies

- Go
- SQLite
- [`modernc.org/sqlite`](https://pkg.go.dev/modernc.org/sqlite)
- [USGS Earthquake GeoJSON Feed](https://earthquake.usgs.gov/earthquakes/feed/v1.0/geojson.php)

## Prerequisites

- Go installed in a version compatible with `go.mod`;
- Internet access to download dependencies and fetch the USGS feed.

## Getting started

Clone the repository:

```bash
git clone https://github.com/yurisalesc/quake-stream.git
cd quake-stream
```

Download dependencies:

```bash
go mod download
```

### 1. Run ingestion

```bash
go run ./cmd/ingest
```

The command fetches the USGS feed, normalizes the events, and stores them in the local `quakestream.db` file. It logs the number of events processed.

Processed events are not necessarily new records: an existing event may be updated or ignored.

### 2. Start the API

```bash
go run ./cmd/api
```

The API will be available at `http://localhost:8080`.

Run both commands from the project root. They use the relative path `quakestream.db` and must access the same file.

### 3. Query earthquakes

List all stored events:

```bash
curl 'http://localhost:8080/earthquakes'
```

Filter by minimum magnitude:

```bash
curl 'http://localhost:8080/earthquakes?min_magnitude=4'
```

Combine region and minimum magnitude filters:

```bash
curl 'http://localhost:8080/earthquakes?region=Alaska&min_magnitude=4'
```

The region filter performs a text search against the USGS `place` field; it is not a geographic search by coordinates. Results are ordered by occurrence time, newest first.

The minimum magnitude is inclusive. An invalid `min_magnitude` returns `400 Bad Request`.

### Health check

```bash
curl -i http://localhost:8080/health
```

Response:

```json
{"status":"ok"}
```

## Idempotency

The USGS event ID is the primary key for each earthquake. When saving an event:

- A new ID creates a record.
- An existing ID is updated if the incoming version is newer.
- An older version or one with the same update timestamp is ignored.

This allows ingestion to run repeatedly without creating duplicates or letting older revisions overwrite newer ones.

## Tests

Run the test suite:

```bash
go test ./...
```

The tests cover normalization, parsing, the HTTP client, persistence, and API handlers.

## Limitations

- Ingestion is manual and uses the past-hour feed.
- Region filtering is text-based; case-insensitive matching works for ASCII characters.
- Events are saved individually. If ingestion fails partway through a batch, previously saved events remain in the database.
