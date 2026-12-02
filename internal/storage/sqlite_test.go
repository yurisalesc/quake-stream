package storage

import "testing"

func TestOpenCreateEarthquakesTable(t *testing.T) {
	db, err := Open(":memory:")
	if err != nil {
		t.Fatalf("Open() returned an unexpected error: %v", err)
	}
	defer db.Close()

	var tableName string

	err = db.QueryRow(`
		SELECT name
		FROM sqlite_master
		WHERE type='table' AND name='earthquakes'
	`).Scan(&tableName)
	if err != nil {
		t.Fatalf("Earthquakes table was not created: %v", err)
	}

	if tableName != "earthquakes" {
		t.Errorf("Table name = %q; Want %q", tableName, "earthquakes")
	}
}
