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
	data := string(input)
	lines := strings.Split(data, "\n")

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
	STD := math.Sqrt(variance)

	fmt.Printf("Average: %.0f\n", average)
	fmt.Printf("Median: %.0f\n", median)
	fmt.Printf("Variance: %.0f\n", variance)
	fmt.Printf("Standard Deviation: %.0f\n", STD)
}

func findMed(numbers []float64, count int) float64 {
	if count%2 == 0 {
		average := (numbers[count/2] + numbers[(count/2)-1]) / 2
		return average
	}
	return numbers[count/2]
}

func getSum(numbers []float64) (float64, int) {
	total := 0.0
	count := 0
	for _, num := range numbers {
		total += num
		count++
	}
	return total, count
}
