# Question 9 — Investment Surpass Calculator (Go)

A Go program that determines the minimum number of years required for Bob’s investment to surpass Alice’s, based on initial amounts and annual interest rates.

## Features
- Simulates compound interest growth year-by-year
- Detects early if Bob can never surpass Alice
- Handles equal or higher initial balance cases
- Returns:
  - number of years, or  
  - `-1` if impossible

## Run
```bash
cd no9
go run main.go
```

### Output Example
```bash
2
```

## Files
```bash
no9/
├── go.mod
└── main.go
└── README.md
```

## Logic Summary
- If bobRate <= aliceRate, Bob can’t surpass unless starting higher
- Otherwise simulate:
  - alice = alice * (1 + aliceRate)
  - bob = bob * (1 + bobRate)
  - count years until bob > alice