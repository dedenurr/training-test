# Question 4 — Minimum Spanning Tree Path Cost (Go)

A Go program that builds a Minimum Spanning Tree (MST) using **Kruskal’s algorithm** and computes the minimum-cost path between two nodes using DFS.

## Features
- Constructs MST using Kruskal + Union-Find
- Handles undirected weighted graphs
- DFS to compute cost between source → destination inside MST
- Returns `-1` if no path exists

## Run
```bash
cd no4
go run main.go
```

### Output Example
```bash
Minimum MST path cost: 7
```

## Files
```bash
no4/
├── go.mod
└── main.go
└── README.md
```

### MST Logic
- Sort edges by weight
- Add edges using Union-Find
- Build adjacency list for MST
- DFS to find path cost