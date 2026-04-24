# math-skills
Description
This project is a statistical analysis tool written in Go. It reads a population data set from a text file and calculates four key statistical metrics: Average, Median, Variance, and Standard Deviation.

The program is designed to process data where each value is presented on a new line, representing a statistical population.

Objectives
The primary goal of this project was to implement mathematical formulas for:

Average (Mean)

Median (Handling both even and odd data sets)

Variance (Population variance)

Standard Deviation

Installation
Ensure you have Go installed on your system.

Clone or download this repository.

Navigate to the project directory.

Usage
To run the program, provide the path to your data file (e.g., data.txt) as a command-line argument:

Bash
go run main.go data.txt
Data Format

The input file should contain one integer per line, like so:

Plaintext
189
113
121
114
...
Implementation Details
Rounding: All final results are rounded to the nearest integer before being displayed, as per the project requirements.

Precision: Calculations for Variance and Standard Deviation are performed using float64 to maintain high precision before the final rounding step.

Sorting: The program utilizes the sort package to accurately determine the Median of the data set.

Testing
To verify the results against the auditor's expected output:

Run the provided script to generate a random data set: ./bin/math-skills.

Run this program using the generated data.txt.

Compare the outputs for accuracy.
