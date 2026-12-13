package expense

import (
	"testing"
	"time"
)

func TestAddExpense(t *testing.T) {
	s := NewService(nil)

	e := Expense{
		Title:    "Lunch",
		Amount:   250,
		Category: "Food",
		Date:     time.Date(2026, 12, 13, 0, 0, 0, 0, time.UTC),
	}

	err := s.Add(e)

	if err != nil {
		t.Fatal(err)
	}

	expenses := s.List()

	if len(expenses) != 1 {
		t.Fatalf("expected 1 expense, got %d", len(expenses))
	}

	if expenses[0].ID != 1 {
		t.Errorf("expected ID 1, got %d", expenses[0].ID)
	}
}

func TestAddInvalidExpense(t *testing.T) {
	s := NewService(nil)

	e := Expense{
		Title:    "",
		Amount:   100,
		Category: "Food",
	}

	if err := s.Add(e); err == nil {
		t.Error("expected validation error")
	}
}

func TestUpdateExpense(t *testing.T) {
	s := NewService(nil)

	e := Expense{
		Title:    "Lunch",
		Amount:   200,
		Category: "Food",
	}

	if err := s.Add(e); err != nil {
		t.Fatal(err)
	}

	updated := Expense{
		ID:       1,
		Title:    "Dinner",
		Amount:   500,
		Category: "Food",
	}

	if err := s.Update(updated); err != nil {
		t.Fatal(err)
	}

	if s.List()[0].Title != "Dinner" {
		t.Error("expense was not updated")
	}
}

func TestDeleteExpense(t *testing.T) {
	s := NewService(nil)

	if err := s.Add(Expense{
		Title:    "Travel",
		Amount:   100,
		Category: "Transport",
	}); err != nil {
		t.Fatal(err)
	}

	if err := s.Delete(1); err != nil {
		t.Fatal(err)
	}

	if len(s.List()) != 0 {
		t.Error("expense was not deleted")
	}
}

func TestTotal(t *testing.T) {
	s := NewService(nil)

	s.Add(Expense{Title: "Food", Amount: 200, Category: "Food"})
	s.Add(Expense{Title: "Travel", Amount: 300, Category: "Transport"})

	if got := s.Total(); got != 500 {
		t.Errorf("expected 500, got %.2f", got)
	}
}

func TestCategorySummary(t *testing.T) {
	s := NewService(nil)

	s.Add(Expense{Title: "Lunch", Amount: 200, Category: "Food"})
	s.Add(Expense{Title: "Dinner", Amount: 300, Category: "Food"})
	s.Add(Expense{Title: "Cab", Amount: 100, Category: "Transport"})

	result := s.CategorySummary()

	if result["Food"] != 500 {
		t.Errorf("expected Food total 500, got %.2f", result["Food"])
	}

	if result["Transport"] != 100 {
		t.Errorf("expected Transport total 100, got %.2f", result["Transport"])
	}
}

func TestMonthlySummary(t *testing.T) {
	s := NewService(nil)

	s.Add(Expense{
		Title:    "Lunch",
		Amount:   200,
		Category: "Food",
		Date:     time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC),
	})

	s.Add(Expense{
		Title:    "Travel",
		Amount:   300,
		Category: "Transport",
		Date:     time.Date(2026, 11, 10, 0, 0, 0, 0, time.UTC),
	})

	if got := s.MonthlySummary(2026, 12); got != 200 {
		t.Errorf("expected 200, got %.2f", got)
	}
}
