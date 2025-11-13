package main

import (
	"fmt"
	"sort"
)

// Account table
type Account struct {
	ID       int
	Username string
	Email    string
}

// Tariff table
type Tariff struct {
	ID   int
	Name string
	Cost float64
}

// Readings table
type Reading struct {
	AccountID int
	TariffID  int
	Amount    int // consumption amount
}

type ReportRow struct {
	Username             string
	Email                string
	MostFrequentTariff   string
	TotalConsumption     int
	AvgCostPerReading    float64
}

func generateReport(accounts []Account, tariffs []Tariff, readings []Reading) []ReportRow {
	// Maps for quick lookup
	tariffByID := make(map[int]Tariff)
	for _, t := range tariffs {
		tariffByID[t.ID] = t
	}

	// Group readings per account
	readingsByAccount := make(map[int][]Reading)
	for _, r := range readings {
		readingsByAccount[r.AccountID] = append(readingsByAccount[r.AccountID], r)
	}

	var result []ReportRow

	for _, acc := range accounts {
		userReadings := readingsByAccount[acc.ID]

		if len(userReadings) == 0 {
			continue // user with no readings can be skipped
		}

		// Aggregate data
		totalConsumption := 0
		totalCost := 0.0

		// For most frequent tariff
		tariffFreq := make(map[int]int)

		for _, r := range userReadings {
			totalConsumption += r.Amount

			// Add cost
			tariff := tariffByID[r.TariffID]
			totalCost += tariff.Cost

			// Count frequency
			tariffFreq[r.TariffID]++
		}

		// Determine most frequent tariff
		maxFreq := -1
		mostFrequent := ""
		for tID, freq := range tariffFreq {
			if freq > maxFreq {
				maxFreq = freq
				mostFrequent = tariffByID[tID].Name
			}
		}

		avgCost := totalCost / float64(len(userReadings))

		result = append(result, ReportRow{
			Username:           acc.Username,
			Email:              acc.Email,
			MostFrequentTariff: mostFrequent,
			TotalConsumption:   totalConsumption,
			AvgCostPerReading:  float64(int(avgCost*100)) / 100, // round to 2 decimal places
		})
	}

	// Sort by username ASC
	sort.Slice(result, func(i, j int) bool {
		return result[i].Username < result[j].Username
	})

	return result
}


func main() {
	accounts := []Account{
		{ID: 1, Username: "alice", Email: "alice@mail.com"},
		{ID: 2, Username: "bob", Email: "bob@mail.com"},
	}

	tariffs := []Tariff{
		{ID: 1, Name: "A", Cost: 2.5},
		{ID: 2, Name: "B", Cost: 3.0},
		{ID: 3, Name: "C", Cost: 5.0},
	}

	readings := []Reading{
		{AccountID: 1, TariffID: 1, Amount: 10},
		{AccountID: 1, TariffID: 1, Amount: 20},
		{AccountID: 1, TariffID: 2, Amount: 15},

		{AccountID: 2, TariffID: 3, Amount: 5},
		{AccountID: 2, TariffID: 3, Amount: 7},
	}

	report := generateReport(accounts, tariffs, readings)

	for _, r := range report {
		fmt.Printf("%s | %s | %s | total=%d | avg=%.2f\n",
			r.Username, r.Email, r.MostFrequentTariff,
			r.TotalConsumption, r.AvgCostPerReading)
	}
}
