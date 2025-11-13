package repository

import (
	"no10-clean-architect/internal/domain"
)

type ReportRepository interface {
	GetCustomers() []domain.Customer
	GetBalances() []domain.Balance
	GetTransactions() []domain.Transaction
}

type reportRepository struct {
	customers    []domain.Customer
	balances     []domain.Balance
	transactions []domain.Transaction
}

func NewReportRepository() ReportRepository {
	return &reportRepository{
		customers: []domain.Customer{
			{ID: 1, IBAN: "DE001", Name: "Alice"},
			{ID: 2, IBAN: "DE002", Name: "Bob"},
			{ID: 3, IBAN: "DE003", Name: "Charlie"},
		},
		balances: []domain.Balance{
			{CustomerID: 1, Amount: -52.75},
			{CustomerID: 2, Amount: 20.00},
			{CustomerID: 3, Amount: -5.50},
		},
		transactions: []domain.Transaction{
			{ID: 1, CustomerID: 1, Amount: -10},
			{ID: 2, CustomerID: 1, Amount: -5},
			{ID: 3, CustomerID: 3, Amount: -2},
		},
	}
}

func (r *reportRepository) GetCustomers() []domain.Customer {
	return r.customers
}

func (r *reportRepository) GetBalances() []domain.Balance {
	return r.balances
}

func (r *reportRepository) GetTransactions() []domain.Transaction {
	return r.transactions
}
