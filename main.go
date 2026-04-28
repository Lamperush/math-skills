package main

import (
	"fmt"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Println("Error. Wrong argument.")
		return
	}

	input, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Println("Error. File input is incorrect.")
		return
	}
	lines := strings.Split(string(input), "\n")

	var numbers []float64

	for _, line := range lines {
		if line == "" {
			continue // Skip empty lines
		}
		val, err := strconv.ParseFloat(line, 64)
		if err != nil {
			// Handle lines that aren't numbers
			continue
		}
		numbers = append(numbers, val)
	}
	if len(numbers) == 0 {
		fmt.Println("Error. No data to calculate.")
		return
	}
	sort.Float64s(numbers)
	sum, count := getSum(numbers)

	// finding average
	average := sum / float64(count)
	// finding median
	median := findMed(numbers, count)

	// finding variance
	sumOfSubs := 0.0
	for _, num := range numbers {
		sumOfSubs += math.Pow(num-average, 2)
	}
	variance := sumOfSubs / float64((count))
	// finding standard deviation
	standardDeviation := math.Sqrt(variance)

	fmt.Printf("Average: %.0f\n", average)
	fmt.Printf("Median: %.0f\n", median)
	fmt.Printf("Variance: %.0f\n", variance)
	fmt.Printf("Standard Deviation: %.0f\n", standardDeviation)
}
