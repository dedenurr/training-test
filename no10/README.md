# Question 10 — Negative Balance Report (Go)

A Go program that generates a financial report showing all customers who have a **negative balance**, along with their total number of transactions.  
Results are sorted ascending by balance (largest debtors first).

## Features
- Filters customers with negative balances
- Counts number of transactions per customer
- Sorts results by amount ascending
- Pure Go, no SQL or database required

## Run
```bash
cd no10
go run main.go
```

### Output Example
```bash
DE001 | -52.75 | 2
DE003 | -5.50  | 1
```

## Files
```bash
no10/
├── go.mod
└── main.go
└── README.md
```

## Logic Summary
- Map customers by ID
- Map balances per customer
- Count transactions per customer
- Include only those with amount < 0
- Sort final report by amount (ASC)