# Go Expense Tracker

A command-line personal expense management application built using Go. It supports expense management, category-wise analysis, monthly reports, and persistent JSON storage.

## Features

- Add, view, update and delete expenses
- Automatic unique expense IDs
- Category-wise expense summaries
- Monthly spending reports
- JSON-based persistent storage
- Input validation and error handling
- Unit testing

## Tech Stack

- Go
- JSON
- Go Standard Library
- Go Testing Package

## Project Structure

```text
go-expense-tracker/
├── cmd/
│   └── main.go
├── internal/
│   ├── expense/
│   │   ├── model.go
│   │   ├── service.go
│   │   └── service_test.go
│   └── storage/
│       ├── json.go
│       └── json_test.go
├── data/
│   └── expenses.json
├── go.mod
└── README.md
```

## File Responsibilities

### cmd/main.go
The application entry point. Handles the CLI menu, user input, application flow, and communication between the service and storage packages.

### internal/expense/model.go
Defines the Expense struct, which represents an expense with its ID, title, amount, category and date.

### internal/expense/service.go
Contains the business logic for adding, updating, deleting and listing expenses. Also calculates total spending, category summaries and monthly reports.

### internal/expense/service_test.go
Contains unit tests for expense operations, validation, updates, deletion and expense calculations.

### internal/storage/json.go
Implements JSON persistence. Converts expense records into JSON for storage and loads saved JSON data back into Go structures.

### internal/storage/json_test.go
Tests JSON saving and loading, including handling missing files.

### data/expenses.json
Stores expense records persistently so that data remains available between application executions.

### go.mod
Defines the Go module and manages the project's dependencies.

## Application Workflow

1. Application starts and loads existing expense records.
2. JSON data is converted into Go Expense structures.
3. The service manages expense records in memory.
4. The user performs operations through the CLI.
5. Changes are saved back to the JSON file.
6. The next execution restores the saved records.

## Installation

Clone the repository:

```bash
git clone https://github.com/Anujmishra2005/go-expense-tracker.git
cd go-expense-tracker
```

Run the application:

```bash
go run ./cmd
```

Run tests:

```bash
go test ./...
```

Run tests with verbose output:

```bash
go test -v ./...
```

Format code:

```bash
go fmt ./...
```

## Go Concepts Learned

- Structs and methods
- Slices and maps
- Pointer receivers
- JSON serialization and deserialization
- File handling
- Packages and modules
- Error handling
- Date and time handling
- Table-driven unit testing
- Separation of business logic and storage
