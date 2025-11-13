package domain

// ReportRow is a schema used specifically for negative balance reports
type ReportRow struct {
	IBAN             string  `json:"iban"`
	Amount           float64 `json:"amount"`
	TransactionCount int     `json:"transaction_count"`
}
