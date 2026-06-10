package integration

import (
	"testing"

	"shortvideo-script-api/src/database"
	"shortvideo-script-api/src/seed"
)

func TestDatabaseInitialization(t *testing.T) {
	err := database.Init("./data/test_integration.db")
	if err != nil {
		t.Fatalf("Failed to initialize database: %v", err)
	}

	err = seed.Initialize()
	if err != nil {
		t.Fatalf("Failed to seed data: %v", err)
	}
}

func TestDatabaseReset(t *testing.T) {
	err := database.Reset("./data/test_reset.db")
	if err != nil {
		t.Fatalf("Failed to reset database: %v", err)
	}

	err = seed.Initialize()
	if err != nil {
		t.Fatalf("Failed to seed data after reset: %v", err)
	}
}