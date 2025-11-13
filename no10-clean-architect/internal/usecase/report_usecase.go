package usecase

import (
	"no10-clean-architect/internal/domain"
	"no10-clean-architect/internal/repository"
	"sort"
)

type ReportUsecase interface {
	GenerateNegativeBalanceReport() []domain.ReportRow
}

type reportUsecase struct {
	repo repository.ReportRepository
}

func NewReportUsecase(repo repository.ReportRepository) ReportUsecase {
	return &reportUsecase{repo: repo}
}

func (u *reportUsecase) GenerateNegativeBalanceReport() []domain.ReportRow {

	customers := u.repo.GetCustomers()
	balances := u.repo.GetBalances()
	transactions := u.repo.GetTransactions()

	// Maps
	balanceByCustomer := make(map[int]float64)
	for _, b := range balances {
		balanceByCustomer[b.CustomerID] = b.Amount
	}

	txCount := make(map[int]int)
	for _, tx := range transactions {
		txCount[tx.CustomerID]++
	}

	var results []domain.ReportRow

	for _, c := range customers {
		bal := balanceByCustomer[c.ID]
		if bal < 0 { // only negative balances
			results = append(results, domain.ReportRow{
				IBAN:             c.IBAN,
				Amount:           bal,
				TransactionCount: txCount[c.ID],
			})
		}
	}

	// Sort ascending by amount (biggest debtor first)
	sort.Slice(results, func(i, j int) bool {
		return results[i].Amount < results[j].Amount
	})

	return results
}
