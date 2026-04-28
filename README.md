# Math Skills - Statistics

## Description
This program reads a list of numbers from a file and calculates four statistical metrics: Average, Median, Variance, and Standard Deviation.

## How to Run
1. Save your data in a file (e.g., data.txt).
2. Run the command:
   go run . data.txt

## Expected Output
The results are printed as rounded integers:
Average: 35
Median: 4
Variance: 5
Standard Deviation: 65

## Features
- Calculates Population Variance (divided by N).
- Handles large datasets using the Go standard library.
- Rounds all final results to the nearest integer.