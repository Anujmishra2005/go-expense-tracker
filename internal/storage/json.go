package storage

import (
	"encoding/json"
	"os"

	"github.com/Anujmishra2005/go-expense-tracker/internal/expense"
)

func Save(path string, expenses []expense.Expense) error {
	data, err := json.MarshalIndent(expenses, "", "    ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}

func Load(path string) ([]expense.Expense, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var expenses []expense.Expense

	err = json.Unmarshal(data, &expenses)
	if err != nil {
		return nil, err
	}

	return expenses, nil
}
