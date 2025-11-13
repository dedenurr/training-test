package main

import (
	"fmt"
	"strconv"
	"strings"
)

// Convert array to string key for memo
func arrKey(arr []int, k int) string {
	var sb strings.Builder
	for _, v := range arr {
		sb.WriteString(strconv.Itoa(v))
		sb.WriteByte(',')
	}
	sb.WriteByte('|')
	sb.WriteString(strconv.Itoa(k))
	return sb.String()
}

// DFS + Memo
func dfs(arr []int, k int, memo map[string]int64) int64 {
	if k == 0 || len(arr) == 0 {
		return 0
	}

	key := arrKey(arr, k)
	if val, ok := memo[key]; ok {
		return val
	}

	var best int64 = 0

	for i := 0; i < len(arr); i++ {
		val := arr[i]

		// partitions
		left := arr[:i]
		right := arr[i+1:]

		var keep []int
		// choose larger partition
		if len(left) >= len(right) { // includes tie (discard left)
			keep = append([]int{}, right...)
		} else {
			keep = append([]int{}, left...)
		}

		// weaken remaining buildings
		for idx := range keep {
			keep[idx] -= val
			if keep[idx] < 0 {
				keep[idx] = 0
			}
		}

		current := int64(val) + dfs(keep, k-1, memo)
		if current > best {
			best = current
		}
	}

	memo[key] = best
	return best
}

func getDemolitionScore(arr []int, k int) int64 {
	memo := make(map[string]int64)
	return dfs(arr, k, memo)
}

// Demo
func main() {
	arr := []int{10, 2, 8, 5}
	k := 2

	result := getDemolitionScore(arr, k)
	fmt.Println("Maximum Score:", result)
}
