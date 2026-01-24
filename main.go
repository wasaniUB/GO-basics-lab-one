package main

import (
	"fmt"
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

func main() {

}
