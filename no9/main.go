package main

import "fmt"

func minYearsToSurpass(aliceInitial, bobBonus float64, aliceRate, bobRate float64) int {
	// Jika Bob tidak punya peluang untuk menyusul
	// Syarat: bobRate > aliceRate
	if bobRate <= aliceRate {
		// Kecuali kalau Bob sudah lebih besar di awal
		if bobBonus > aliceInitial {
			return 0
		}
		return -1
	}

	years := 0
	alice := aliceInitial
	bob := bobBonus

	for {
		if bob > alice {
			return years
		}

		// Update nilai setelah satu tahun
		alice = alice * (1 + aliceRate)
		bob = bob * (1 + bobRate)
		years++

		// Safety limit (optional)
		// Jika sudah terlalu lama dan tidak nyusul, anggap -1
		if years > 1_000_000 {
			return -1
		}
	}
}

func main() {
	fmt.Println(minYearsToSurpass(1000, 800, 0.05, 0.08)) // contoh
}
