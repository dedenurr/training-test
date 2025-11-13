# Question 8 — Product Validator API (Go + Gin)

A Go REST API that validates incoming `Product` objects based on strict business rules.  
If validation fails, it returns HTTP **400** with a list of error messages (in correct order).  
If valid, it returns HTTP **200**.

## Features
- Validates:
  - SKU required + must match `SKU-XXXXXXXX`
  - productName required
  - quantityInStock ≥ 0
  - price > 0
  - category required + must be one of: Electronics, Books, Apparel, Home Goods
- Returns errors in field order
- Uses Gin for routing & JSON binding

## Run
```bash
cd no8
go run main.go
```

### Example Request
```bash
curl -X POST http://localhost:8080/products \
  -H "Content-Type: application/json" \
  -d '{"sku":"SKU-123","productName":"","quantityInStock":-1,"price":0,"category":"Food"}'
```

### Example Error Response
```bash
{
  "errors": [
    "The sku must be in the format SKU-XXXXXXXX",
    "The productName is a mandatory field",
    "The quantityInStock cannot be negative",
    "The price must be greater than zero",
    "Invalid product category"
  ]
}
```

## Files
```bash
no8/
├── go.mod
└── main.go
└── README.md
```

## Endpoint
```bash
POST /products
```
