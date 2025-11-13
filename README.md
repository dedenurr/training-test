# Golang Technical Test Solutions (Questions 1–10)

This repository contains complete solutions for 10 Golang technical test problems, covering APIs, algorithms, data structures, SQL logic, validation, recursion, heap optimization, OOP simulation, and Clean Architecture.

Each question is placed in its own folder with isolated `main.go`, `go.mod`, and a dedicated README.

---

## 📂 Folder Overview

### **Question 1 — Football Match Goal Counter**
Fetches paginated football match results via HTTP API and calculates total goals scored by a team in a given year.

### **Question 2 — Employee Performance Rating**
Formats employee performance ratings based on score mapping rules.  
Includes Go version and SQL equivalent.

### **Question 3 — Customer Consumption Report**
Computes:
- most frequent tariff  
- total consumption  
- average cost per reading  
Includes SQL version.

### **Question 4 — Minimum Spanning Tree Path Cost**
Builds MST using Kruskal + Union-Find and computes path cost using DFS.

### **Question 5 — Demolition Score Optimization**
DFS + memoization to find maximum achievable demolition score.

### **Question 6 — Minimum Clearance Penalty**
Min-heap algorithm to minimize penalty when selling inventory.

### **Question 7 — Vehicle Abstract Class (Car & Truck)**
Implements OOP-style abstract Vehicle with Car and Truck behaviors using Go interfaces + embedding.

### **Question 8 — Product Validator API**
Gin-based REST API validating product fields (SKU format, category, stock, price, etc.).

### **Question 9 — Investment Surpass Calculator**
Simulates compound growth to find when Bob’s investment surpasses Alice’s.

### **Question 10 — Negative Balance Report (Clean Architecture)**
Full Clean Architecture application generating negative balance financial reports.

---

## 🧰 Requirements
- Go 1.18 or higher
- Gin (for Question 8 and 10)
- Internet (for API in Question 1)

---

## ▶️ Running Any Question
From root folder:
```bash
cd noX
go run main.go
Replace X with the question number (1–10).
```

## 📄 License
MIT License — free to use, study, and modify.