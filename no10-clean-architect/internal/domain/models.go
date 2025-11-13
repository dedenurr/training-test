package domain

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
	Date        string
}
