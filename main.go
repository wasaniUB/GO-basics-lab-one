package main

import (
	"fmt"
	"sort"
)

// part-1
func CelsiusToFahrenheit(celsius float64) (float64, error) {
	if celsius < -273.15 {
		return 0, fmt.Errorf("temperature below absolute zero")
	}
	var fahrenheit float64 = (celsius * 9 / 5) + 32
	return fahrenheit, nil
}

func FahrenheitToCelsius(fahrenheit float64) (float64, error) {
	if fahrenheit < -459.67 {
		return 0, fmt.Errorf("temperature below absolute zero")
	}
	var celsius float64 = (fahrenheit - 32) * 5 / 9
	return celsius, nil
}

// part-2
func Average(numbers []float64) (float64, error) {

	if len(numbers) == 0 {
		return 0, fmt.Errorf("cannot calculate average of empty slice")
	}

	var sum float64 = 0
	for _, v := range numbers {
		sum += v
	}

	average := sum / float64(len(numbers))

	return average, nil
}

func FindMinMax(numbers []int) (min int, max int, err error) {

	if len(numbers) == 0 {
		return 0, 0, fmt.Errorf("cannot find max/min of empty slice")
	}

	max = numbers[0]
	min = numbers[0]

	for _, v := range numbers[1:] {
		if v < min {
			min = v
		}
		if v > max {
			max = v
		}
	}
	return min, max, nil
}

func FilterPositive(numbers []int) []int {
	positive := []int{}

	for _, v := range numbers {
		if v > 0 {
			positive = append(positive, v)
		}
	}

	return positive
}

//bonus

func Median(numbers []float64) (float64, error) {
	if len(numbers) == 0 {
		return 0, fmt.Errorf("cannot calculate median of empty slice")
	}

	sorted := make([]float64, len(numbers))
	copy(sorted, numbers)
	sort.Float64s(sorted)

	mid := len(sorted) / 2

	if len(sorted)%2 == 0 {
		return (sorted[mid-1] + sorted[mid]) / 2, nil
	} else {
		return sorted[mid], nil
	}
}

func main() {

	fmt.Println("Celsius to Fahrenheit:")
	celsius := []float64{0, 25, 100, -10, 37.5}

	for _, c := range celsius {
		f, err := CelsiusToFahrenheit(c)
		if err != nil {
			fmt.Printf("Error: %v", err)
		} else {
			fmt.Printf("%.2f°C = %.2f°F\n", c, f)
		}
	}

	fmt.Println("\nFahrenheit to Celsius:")
	fahrenheit := []float64{32, 77, 212, 14, 99.5}

	for _, f := range fahrenheit {
		c, err := FahrenheitToCelsius(f)
		if err != nil {
			fmt.Printf("Error: %v", err)
		} else {
			fmt.Printf("%.2f°F = %.2f°C\n", f, c)
		}
	}

	numbers := []int{-5, 200, -1123, 2000, 2001, -2002, -3, 2003, 2004, 2005, 2006, 2007, 2008, -2009, 2010, 1, -33, 6, 7}
	fmt.Printf("\nStatistics for %v \n", numbers)

	floatNums := []float64{}
	for _, v := range numbers {
		floatNums = append(floatNums, float64(v))
	}

	avg, err := Average(floatNums)
	if err != nil {
		fmt.Println("Average error:", err)
	} else {
		fmt.Printf("Average: %.2f\n", avg)
	}

	min, max, err := FindMinMax(numbers)
	if err != nil {
		fmt.Println("Min/Max error:", err)
	} else {
		fmt.Printf("Min: %d, Max: %d\n", min, max)
	}

	positives := FilterPositive(numbers)
	fmt.Printf("Positive numbers: %v\n", positives)

	median, err := Median(floatNums)
	if err != nil {
		fmt.Println("Median error:", err)
	} else {
		fmt.Printf("Median: %.2f\n", median)
	}

}
