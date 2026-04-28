package main

import "math"

func findMed(numbers []float64, count int) float64 {
	if count%2 == 0 {
		average := (numbers[count/2] + numbers[(count/2)-1]) / 2
		return math.Floor(average + 0.5)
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
