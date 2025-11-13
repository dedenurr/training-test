## 📁 no10-clean-architect — Negative Balance Report (Go Clean Architecture)

A Clean Architecture implementation in Go that generates a financial report listing all customers with negative balances, along with their transaction counts.
Results are sorted ascending by debt amount (largest debtor first).

## 🚀 Features
- Clean Architecture (handler → usecase → repository → domain)
- In-memory repository (no database required)
- Outputs IBAN, amount, and transaction count
- Sorted by negative balance (ASC)
- Modular folder structure & dependency injection

## 📂 Project Structure
```bash
no10-clean-architect/
├── cmd/
│   └── server/
│       └── main.go
│
├── internal/
│   ├── domain/
│   │   ├── models.go
│   │   └── report.go
│   │
│   ├── handler/
│   │   └── report_handler.go
│   │
│   ├── repository/
│   │   └── report_repository.go
│   │
│   └── usecase/
│       └── report_usecase.go
│
└── pkg/
    └── server.go
```

## Run the Service
```bash
cd no10-clean-architect
go run cmd/server/main.go
```

### Server will start on:
```bash
http://localhost:8080
```

## API Endpoint
```bash
GET /reports/negative-balances
```

## Example Curl
```bash
curl http://localhost:8080/reports/negative-balances
```

## Example Response
```bash
{
  "data": [
    {
      "iban": "DE001",
      "amount": -52.75,
      "transaction_count": 2
    },
    {
      "iban": "DE003",
      "amount": -5.50,
      "transaction_count": 1
    }
  ]
}

```

### 🛠 Architecture Summary
- repository → holds in-memory customer, balance, transaction data
- usecase → business logic for generating report
- handler → HTTP adapter (Gin)
- domain → data structures
- pkg/server.go → simple server wrapper