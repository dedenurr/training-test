# Question 2 — Employee Performance Rating (Go)

A Go program that prints each employee’s performance rating based on their score, sorted by EmployeeID.

## Features
- Maps PerformanceScore → rating string
- Supports 4 rating levels:
  - <50: Needs Improvement
  - 50–74: Meets Expectations
  - 75–89: Exceeds Expectations
  - ≥90: Outstanding
- Sorts employees by EmployeeID ascending
- Prints formatted output

## Run
```bash
cd no2
go run main.go
```

### Output Example
```bash
Alice Johnson (ID: 1) has a performance rating of: Outstanding
Bob Martin (ID: 2) has a performance rating of: Meets Expectations
Cindy Brown (ID: 3) has a performance rating of: Needs Improvement
```

## FIles
```bash
no2/
├── go.mod
└── main.go
└── README.md
```