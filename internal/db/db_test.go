package db_test

import (
	"os"
	"testing"

	"tallybird/internal/db"
	"tallybird/internal/models"
)

func getTestDBURL() string {
	dbURL := os.Getenv("TEST_DB_URL")
	if dbURL == "" {
		return "localhost:3050/test.fdb"
	}
	return dbURL
}

func setupTestDB(t *testing.T) *db.DB {
	dbConn, err := db.New(getTestDBURL())
	if err != nil {
		t.Skipf("Skipping test: could not connect to database: %v", err)
	}

	if err := dbConn.TruncateTestData(); err != nil {
		t.Fatalf("Failed to truncate test data: %v", err)
	}

	return dbConn
}

func TestAdd(t *testing.T) {
	dbConn := setupTestDB(t)
	defer dbConn.Close()

	tests := []struct {
		name    string
		req     models.AddRequest
		wantErr bool
	}{
		{
			name: "simple add",
			req: models.AddRequest{
				Topic: "test.counter",
				Value: 1,
			},
			wantErr: false,
		},
		{
			name: "add with value",
			req: models.AddRequest{
				Topic: "test.counter",
				Value: 5,
			},
			wantErr: false,
		},
		{
			name: "add with negative value",
			req: models.AddRequest{
				Topic: "test.counter",
				Value: -3,
			},
			wantErr: false,
		},
		{
			name: "add with event date",
			req: models.AddRequest{
				Topic:     "test.counter",
				Value:     1,
				EventDate: stringPtr("24-01-15 10:30:00"),
			},
			wantErr: false,
		},
		{
			name: "add with json",
			req: models.AddRequest{
				Topic: "test.counter",
				Value: 1,
				JSON:  stringPtr(`{"key": "value"}`),
			},
			wantErr: false,
		},
		{
			name: "invalid event date format",
			req: models.AddRequest{
				Topic:     "test.counter",
				Value:     1,
				EventDate: stringPtr("invalid"),
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tally, err := dbConn.Add(tt.req)
			if (err != nil) != tt.wantErr {
				t.Errorf("Add() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if err != nil {
				return
			}

			if tally.ID == 0 {
				t.Error("Expected ID to be set")
			}
			if tally.Topic != tt.req.Topic {
				t.Errorf("Expected topic %s, got %s", tt.req.Topic, tally.Topic)
			}
			if tally.Change != tt.req.Value {
				t.Errorf("Expected change %d, got %d", tt.req.Value, tally.Change)
			}
		})
	}
}

func TestView(t *testing.T) {
	dbConn := setupTestDB(t)
	defer dbConn.Close()

	topic := "test.view"

	_, err := dbConn.Add(models.AddRequest{Topic: topic, Value: 5})
	if err != nil {
		t.Fatalf("Failed to add tally: %v", err)
	}
	_, err = dbConn.Add(models.AddRequest{Topic: topic, Value: 3})
	if err != nil {
		t.Fatalf("Failed to add tally: %v", err)
	}
	_, err = dbConn.Add(models.AddRequest{Topic: topic, Value: -2})
	if err != nil {
		t.Fatalf("Failed to add tally: %v", err)
	}

	result, err := dbConn.View(models.ViewRequest{Topic: topic})
	if err != nil {
		t.Fatalf("View() error = %v", err)
	}

	if result.Topic != topic {
		t.Errorf("Expected topic %s, got %s", topic, result.Topic)
	}
	if result.Total != 6 {
		t.Errorf("Expected total 6, got %d", result.Total)
	}
}

func TestList(t *testing.T) {
	dbConn := setupTestDB(t)
	defer dbConn.Close()

	topic := "test.list"

	for i := 0; i < 3; i++ {
		_, err := dbConn.Add(models.AddRequest{Topic: topic, Value: 1})
		if err != nil {
			t.Fatalf("Failed to add tally: %v", err)
		}
	}

	t.Run("list by topic", func(t *testing.T) {
		tallies, err := dbConn.List(models.ListRequest{Topic: &topic})
		if err != nil {
			t.Fatalf("List() error = %v", err)
		}
		if len(tallies) != 3 {
			t.Errorf("Expected 3 tallies, got %d", len(tallies))
		}
	})

	t.Run("list all", func(t *testing.T) {
		tallies, err := dbConn.List(models.ListRequest{})
		if err != nil {
			t.Fatalf("List() error = %v", err)
		}
		if len(tallies) < 3 {
			t.Errorf("Expected at least 3 tallies, got %d", len(tallies))
		}
	})

	t.Run("list with date filters", func(t *testing.T) {
		lastDays := 1
		tallies, err := dbConn.List(models.ListRequest{Topic: &topic, LastDays: &lastDays})
		if err != nil {
			t.Fatalf("List() error = %v", err)
		}
		if len(tallies) != 3 {
			t.Errorf("Expected 3 tallies, got %d", len(tallies))
		}
	})
}

func TestShow(t *testing.T) {
	dbConn := setupTestDB(t)
	defer dbConn.Close()

	topic := "test.show"

	tally1, err := dbConn.Add(models.AddRequest{Topic: topic, Value: 1})
	if err != nil {
		t.Fatalf("Failed to add tally: %v", err)
	}

	tally2, err := dbConn.Add(models.AddRequest{Topic: topic, Value: 2})
	if err != nil {
		t.Fatalf("Failed to add tally: %v", err)
	}

	t.Run("show single id", func(t *testing.T) {
		tallies, err := dbConn.Show([]int64{tally1.ID})
		if err != nil {
			t.Fatalf("Show() error = %v", err)
		}
		if len(tallies) != 1 {
			t.Errorf("Expected 1 tally, got %d", len(tallies))
		}
		if tallies[0].ID != tally1.ID {
			t.Errorf("Expected ID %d, got %d", tally1.ID, tallies[0].ID)
		}
	})

	t.Run("show multiple ids", func(t *testing.T) {
		tallies, err := dbConn.Show([]int64{tally1.ID, tally2.ID})
		if err != nil {
			t.Fatalf("Show() error = %v", err)
		}
		if len(tallies) != 2 {
			t.Errorf("Expected 2 tallies, got %d", len(tallies))
		}
	})

	t.Run("show empty ids", func(t *testing.T) {
		tallies, err := dbConn.Show([]int64{})
		if err != nil {
			t.Fatalf("Show() error = %v", err)
		}
		if len(tallies) != 0 {
			t.Errorf("Expected 0 tallies, got %d", len(tallies))
		}
	})
}

func TestConflictingFilters(t *testing.T) {
	dbConn := setupTestDB(t)
	defer dbConn.Close()

	topic := "test.filters"
	lastDays := 1
	lastHours := 1

	_, err := dbConn.List(models.ListRequest{
		Topic:     &topic,
		LastDays:  &lastDays,
		LastHours: &lastHours,
	})

	if err == nil {
		t.Error("Expected error for conflicting filters, got nil")
	}
}

func stringPtr(s string) *string {
	return &s
}
