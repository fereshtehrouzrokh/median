package main

import (
	"fmt"
	"sort"
)

func Median(nums []float64) float64 {
	if len(nums) == 0 {
		return 0
	}

	sorted := append([]float64(nil), nums...)
	sort.Float64s(sorted)

	n := len(sorted)
	mid := n / 2

	if n%2 == 1 {

		return sorted[mid]
	}

	return (sorted[mid-1] + sorted[mid]) / 2
}

func main() {

	fmt.Println("Median of [1, 3, 2]:", Median([]float64{1, 3, 2}))               // 2
	fmt.Println("Median of [10, 20, 30, 40]:", Median([]float64{10, 20, 30, 40})) // 25
}
