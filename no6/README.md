# Question 6 — Minimum Clearance Penalty (Go)

A Go program that minimizes total penalty when selling exactly `m` items from different item types.  
Penalty = number of items remaining of that type at the moment of sale.

The optimal strategy is to always sell from the **smallest remaining quantity**, implemented using a **min-heap**.

## Features
- Min-heap–based greedy algorithm
- Always removes from the smallest quantity pile
- O(m log n) time complexity
- Handles empty or zero-quantity types

## Run
```bash
cd no6
go run main.go
```

### Output Example
```bash
10
```

## Files
```bash
no6/
├── go.mod
└── main.go
└── README.md
```

## Core Logic
- Push all positive quantities into a min-heap
- Repeatedly pop smallest quantity
- Add it to total penalty
- Decrease by 1 and push back if still > 0