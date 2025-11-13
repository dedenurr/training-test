# Question 3 — Customer Consumption Report (Go)

A Go program that generates a customer consumption report containing:
- Most frequently used tariff
- Total consumption
- Average cost per reading (rounded to 2 decimals)

## Features
- Aggregates readings per account
- Computes tariff frequency
- Calculates total consumption and cost
- Sorts output by username (ASC)
- Pure Go, no SQL/database

## Run
```bash
cd no3
go run main.go
```

## Output Example
```bash
alice | alice@mail.com | A | total=45 | avg=2.67
bob   | bob@mail.com   | C | total=12 | avg=5.00
```

## Files
```bash
no3/
├── go.mod
└── main.go
└── README.md
```