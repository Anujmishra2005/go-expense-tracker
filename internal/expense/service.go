package expense

import (
	"errors"
	"sort"
	"strings"
)

type Service struct {
	expenses []Expense
	nextID   int
}

func NewService(expenses []Expense) *Service {
	copied := append([]Expense(nil), expenses...)

	maxID := 0

	for _, e := range copied {
		if e.ID > maxID {
			maxID = e.ID
		}
	}

	return &Service{
		expenses: copied,
		nextID:   maxID + 1,
	}
}

func (s *Service) Add(e Expense) error {
	if strings.TrimSpace(e.Title) == "" {
		return errors.New("title cannot be empty")
	}

	if e.Amount <= 0 {
		return errors.New("amount must be greater than zero")
	}

	if strings.TrimSpace(e.Category) == "" {
		return errors.New("category cannot be empty")
	}

	e.ID = s.nextID
	s.nextID++

	s.expenses = append(s.expenses, e)

	return nil
}

func (s *Service) List() []Expense {
	result := append([]Expense(nil), s.expenses...)

	sort.Slice(result, func(i, j int) bool {
		return result[i].ID < result[j].ID
	})

	return result
}

func (s *Service) Update(e Expense) error {
	for i := range s.expenses {
		if s.expenses[i].ID == e.ID {
			if strings.TrimSpace(e.Title) == "" {
				return errors.New("title cannot be empty")
			}

			if e.Amount <= 0 {
				return errors.New("amount must be greater than zero")
			}

			if strings.TrimSpace(e.Category) == "" {
				return errors.New("category cannot be empty")
			}

			s.expenses[i] = e
			return nil
		}
	}

	return errors.New("expense not found")
}

func (s *Service) Delete(id int) error {
	for i, e := range s.expenses {
		if e.ID == id {
			s.expenses = append(
				s.expenses[:i],
				s.expenses[i+1:]...,
			)

			return nil
		}
	}

	return errors.New("expense not found")
}

func (s *Service) Total() float64 {
	var total float64

	for _, e := range s.expenses {
		total += e.Amount
	}

	return total
}

func (s *Service) CategorySummary() map[string]float64 {
	summary := make(map[string]float64)

	for _, e := range s.expenses {
		summary[e.Category] += e.Amount
	}

	return summary
}

func (s *Service) MonthlySummary(year int, month int) float64 {
	var total float64

	for _, e := range s.expenses {
		if e.Date.Year() == year && int(e.Date.Month()) == month {
			total += e.Amount
		}
	}

	return total
}
