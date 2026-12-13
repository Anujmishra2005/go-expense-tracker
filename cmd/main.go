package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/Anujmishra2005/go-expense-tracker/internal/expense"
	"github.com/Anujmishra2005/go-expense-tracker/internal/storage"
)

const dataFile = "data/expenses.json"

var reader = bufio.NewReader(os.Stdin)

func main() {
	if err := os.MkdirAll("data", 0755); err != nil {
		fmt.Println("Storage error:", err)
		return
	}

	expenses, err := storage.Load(dataFile)

	if err != nil && !os.IsNotExist(err) {
		fmt.Println("Unable to load expenses:", err)
		return
	}

	service := expense.NewService(expenses)

	fmt.Println("===================================")
	fmt.Println("       PERSONAL EXPENSE TRACKER")
	fmt.Println("===================================")

	for {
		showMenu()

		choice := readInt("Enter your choice: ")

		switch choice {
		case 1:
			addExpense(service)
			saveExpenses(service)

		case 2:
			viewExpenses(service)

		case 3:
			updateExpense(service)
			saveExpenses(service)

		case 4:
			deleteExpense(service)
			saveExpenses(service)

		case 5:
			showTotal(service)

		case 6:
			showCategorySummary(service)

		case 7:
			showMonthlySummary(service)

		case 8:
			saveExpenses(service)
			fmt.Println("Thank you for using Expense Tracker!")
			return

		default:
			fmt.Println("Invalid choice. Try again.")
		}
	}
}

func showMenu() {
	fmt.Println("\n========== MAIN MENU ==========")
	fmt.Println("1. Add Expense")
	fmt.Println("2. View All Expenses")
	fmt.Println("3. Update Expense")
	fmt.Println("4. Delete Expense")
	fmt.Println("5. Total Expenses")
	fmt.Println("6. Category Summary")
	fmt.Println("7. Monthly Summary")
	fmt.Println("8. Exit")
	fmt.Println("===============================")
}

func readLine(prompt string) string {
	fmt.Print(prompt)

	input, _ := reader.ReadString('\n')

	return strings.TrimSpace(input)
}

func readInt(prompt string) int {
	for {
		input := readLine(prompt)

		value, err := strconv.Atoi(input)

		if err == nil {
			return value
		}

		fmt.Println("Please enter a valid integer.")
	}
}

func readFloat(prompt string) float64 {
	for {
		input := readLine(prompt)

		value, err := strconv.ParseFloat(input, 64)

		if err == nil {
			return value
		}

		fmt.Println("Please enter a valid amount.")
	}
}

func readDate() time.Time {
	for {
		input := readLine("Enter date (YYYY-MM-DD): ")

		date, err := time.Parse("2006-01-02", input)

		if err == nil {
			return date
		}

		fmt.Println("Invalid date format.")
	}
}

func addExpense(s *expense.Service) {
	fmt.Println("\n--- ADD EXPENSE ---")

	e := expense.Expense{
		Title:    readLine("Enter title: "),
		Amount:   readFloat("Enter amount: "),
		Category: readLine("Enter category: "),
		Date:     readDate(),
	}

	if err := s.Add(e); err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Expense added successfully!")
}

func viewExpenses(s *expense.Service) {
	fmt.Println("\n--- ALL EXPENSES ---")

	expenses := s.List()

	if len(expenses) == 0 {
		fmt.Println("No expenses found.")
		return
	}

	fmt.Printf("%-5s %-20s %-12s %-15s %-12s\n",
		"ID", "Title", "Amount", "Category", "Date")

	for _, e := range expenses {
		fmt.Printf("%-5d %-20s %-12.2f %-15s %-12s\n",
			e.ID,
			e.Title,
			e.Amount,
			e.Category,
			e.Date.Format("2006-01-02"),
		)
	}
}

func updateExpense(s *expense.Service) {
	fmt.Println("\n--- UPDATE EXPENSE ---")

	id := readInt("Enter expense ID: ")

	e := expense.Expense{
		ID:       id,
		Title:    readLine("Enter new title: "),
		Amount:   readFloat("Enter new amount: "),
		Category: readLine("Enter new category: "),
		Date:     readDate(),
	}

	if err := s.Update(e); err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Expense updated successfully!")
}

func deleteExpense(s *expense.Service) {
	fmt.Println("\n--- DELETE EXPENSE ---")

	id := readInt("Enter expense ID: ")

	if err := s.Delete(id); err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Expense deleted successfully!")
}

func showTotal(s *expense.Service) {
	fmt.Printf("\nTotal Expenses: Rs. %.2f\n", s.Total())
}

func showCategorySummary(s *expense.Service) {
	fmt.Println("\n--- CATEGORY SUMMARY ---")

	summary := s.CategorySummary()

	if len(summary) == 0 {
		fmt.Println("No expenses found.")
		return
	}

	for category, amount := range summary {
		fmt.Printf("%-20s Rs. %.2f\n", category, amount)
	}
}

func showMonthlySummary(s *expense.Service) {
	fmt.Println("\n--- MONTHLY SUMMARY ---")

	year := readInt("Enter year: ")
	month := readInt("Enter month (1-12): ")

	if month < 1 || month > 12 {
		fmt.Println("Invalid month.")
		return
	}

	total := s.MonthlySummary(year, month)

	fmt.Printf("Total spending: Rs. %.2f\n", total)
}

func saveExpenses(s *expense.Service) {
	if err := storage.Save(dataFile, s.List()); err != nil {
		fmt.Println("Error saving expenses:", err)
	}
}
