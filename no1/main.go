package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"strconv"
)

type MatchResponse struct {
	Page       int     `json:"page"`
	PerPage    int     `json:"per_page"`
	Total      int     `json:"total"`
	TotalPages int     `json:"total_pages"`
	Data       []Match `json:"data"`
}

type Match struct {
	Team1     string `json:"team1"`
	Team2     string `json:"team2"`
	Team1Goals string `json:"team1goals"`
	Team2Goals string `json:"team2goals"`
}

func fetchMatches(url string) ([]Match, int, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()

	body, _ := ioutil.ReadAll(resp.Body)
	var result MatchResponse
	err = json.Unmarshal(body, &result)
	if err != nil {
		return nil, 0, err
	}

	return result.Data, result.TotalPages, nil
}

func getTotalGoals(team string, year int) (int, error) {
	totalGoals := 0

	// --- Check team as team1 ---
	page := 1
	for {
		url := fmt.Sprintf(
			"https://jsonmock.hackerrank.com/api/football_matches?year=%d&team1=%s&page=%d",
			year, team, page,
		)

		matches, totalPages, err := fetchMatches(url)
		if err != nil {
			return 0, err
		}

		for _, m := range matches {
			goals, _ := strconv.Atoi(m.Team1Goals)
			totalGoals += goals
		}

		if page >= totalPages {
			break
		}
		page++
	}

	// --- Check team as team2 ---
	page = 1
	for {
		url := fmt.Sprintf(
			"https://jsonmock.hackerrank.com/api/football_matches?year=%d&team2=%s&page=%d",
			year, team, page,
		)

		matches, totalPages, err := fetchMatches(url)
		if err != nil {
			return 0, err
		}

		for _, m := range matches {
			goals, _ := strconv.Atoi(m.Team2Goals)
			totalGoals += goals
		}

		if page >= totalPages {
			break
		}
		page++
	}

	return totalGoals, nil
}

func main() {
	var team string
	var year int

	fmt.Println("Enter team name:")
	fmt.Scanln(&team)
	fmt.Println("Enter year:")
	fmt.Scanln(&year)

	total, err := getTotalGoals(team, year)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Total goals:", total)
}
