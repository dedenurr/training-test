package main

import (
	"fmt"
	"sort"
)

type Customer struct {
	ID   int
	IBAN string
	Name string
}

type Balance struct {
	CustomerID int
	Amount     float64
}

type Transaction struct {
	ID          int
	CustomerID  int
	Amount      float64
	TransactionDate string
}

type ReportRow struct {
	IBAN             string
	Amount           float64
	TransactionCount int
}

func generateNegativeBalanceReport(
	customers []Customer,
	balances []Balance,
	transactions []Transaction,
) []ReportRow {

	// Map untuk akses cepat
	customerByID := make(map[int]Customer)
	for _, c := range customers {
		customerByID[c.ID] = c
	}

	// Simpan balance dalam map
	balanceByCustomer := make(map[int]float64)
	for _, b := range balances {
		balanceByCustomer[b.CustomerID] = b.Amount
	}

	// Hitung transaksi per customer
	transactionCount := make(map[int]int)
	for _, t := range transactions {
		transactionCount[t.CustomerID]++
	}

	var results []ReportRow

	for _, c := range customers {
		balance := balanceByCustomer[c.ID]

		// Hanya ambil balance NEGATIF
		if balance < 0 {
			count := transactionCount[c.ID]

			results = append(results, ReportRow{
				IBAN:             c.IBAN,
				Amount:           balance,
				TransactionCount: count,
			})
		}
	}

	// Sort ascending berdasarkan amount (lebih negatif → lebih atas)
	sort.Slice(results, func(i, j int) bool {
		return results[i].Amount < results[j].Amount
	})

	return results
}

func main() {
	customers := []Customer{
		{ID: 1, IBAN: "DE001", Name: "Alice"},
		{ID: 2, IBAN: "DE002", Name: "Bob"},
		{ID: 3, IBAN: "DE003", Name: "Charlie"},
	}

	balances := []Balance{
		{CustomerID: 1, Amount: -52.75},
		{CustomerID: 2, Amount: 20.00},
		{CustomerID: 3, Amount: -5.50},
	}

	transactions := []Transaction{
		{ID: 1, CustomerID: 1, Amount: -10},
		{ID: 2, CustomerID: 1, Amount: -5},
		{ID: 3, CustomerID: 3, Amount: -2},
	}

	report := generateNegativeBalanceReport(customers, balances, transactions)

	for _, r := range report {
		fmt.Printf("%s | %.2f | %d\n", r.IBAN, r.Amount, r.TransactionCount)
	}
}
