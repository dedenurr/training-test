# Question 5 — Demolition Score Optimization (Go)

A Go program that computes the **maximum demolition score** by recursively choosing buildings to demolish while applying partition and weakening rules. Uses **DFS + memoization** to avoid exponential recomputation.

## Features
- Recursive DFS exploring all demolition sequences
- Memoization using encoded array state keys
- Handles weakening of remaining buildings
- Supports tie-breaking rule (discard left partition)
- Returns maximum achievable score after exactly `k` moves

## Run
```bash
cd no5
go run main.go
```

### Output Example
```bash
Output Example
```

## Files
```bash
no5/
├── go.mod
└── main.go
└── README.md
```

### Core Logic
- Convert array + k → memo key
- Try demolishing each position
- Keep the larger partition
- Weaken remaining buildings
- DFS with memo to compute best score