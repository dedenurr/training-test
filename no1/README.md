# Question 1 — Football Match Goal Counter (Go)

A Go program that calculates the total number of goals scored by a football team in a specific year using the Hackerrank football matches API.

## Features
- Fetches paginated API results
- Sums goals where the team is team1 or team2
- Converts goal strings → integers
- Handles all pages automatically

## Run
```bash
cd question1
go run main.go
```

## Usage
### Program will prompt:
```bash
Enter team name:
Enter year:
```

### Output Example
```bash
Total goals: 105
```

## Files
```bash
no1/
├── go.mod
└── main.go
└── README.md

```

## API Endpoint
```bash
https://jsonmock.hackerrank.com/api/football_matches
```