package storage

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/Anujmishra2005/go-expense-tracker/internal/expense"
)

func TestSaveAndLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "expenses.json")

	original := []expense.Expense{
		{
			ID:       1,
			Title:    "Lunch",
			Amount:   250,
			Category: "Food",
			Date:     time.Date(2026, 12, 13, 0, 0, 0, 0, time.UTC),
		},
	}

	if err := Save(path, original); err != nil {
		t.Fatal(err)
	}

	loaded, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}

	if len(loaded) != 1 {
		t.Fatalf("expected 1 expense, got %d", len(loaded))
	}

	if loaded[0].Title != original[0].Title {
		t.Errorf("expected %s, got %s",
			original[0].Title, loaded[0].Title)
	}

	if loaded[0].Amount != original[0].Amount {
		t.Errorf("expected %.2f, got %.2f",
			original[0].Amount, loaded[0].Amount)
	}
}

func TestLoadMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.json")

	_, err := Load(path)

	if err == nil {
		t.Error("expected error for missing file")
	}
}
