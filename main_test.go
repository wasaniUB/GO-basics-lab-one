package main

import (
	"testing"
)

// part-1
func TestCelsiusToFahrenheit(t *testing.T) {
	tests := []struct {
		input    float64
		expected float64
		hasError bool
	}{
		{0, 32, false},
		{100, 212, false},
		{-300, 0, true},
	}

	for _, test := range tests {
		result, err := CelsiusToFahrenheit(test.input)
		if test.hasError {
			if err == nil {
				t.Errorf("Expected error for input %.2f, got nil", test.input)
			}
		} else {
			if err != nil {
				t.Errorf("Unexpected error for input %.2f: %v", test.input, err)
			} else if result != test.expected {
				t.Errorf("For input %.2f, expected %.2f but got %.2f", test.input, test.expected, result)
			}
		}
	}
}

func TestFahrenheitToCelsius(t *testing.T) {
	tests := []struct {
		input    float64
		expected float64
		hasError bool
	}{
		{32, 0, false},
		{212, 100, false},
		{-500, 0, true},
	}

	for _, test := range tests {
		result, err := FahrenheitToCelsius(test.input)
		if test.hasError {
			if err == nil {
				t.Errorf("Expected error for input %.2f, got nil", test.input)
			}
		} else {
			if err != nil {
				t.Errorf("Unexpected error for input %.2f: %v", test.input, err)
			} else if result != test.expected {
				t.Errorf("For input %.2f, expected %.2f but got %.2f", test.input, test.expected, result)
			}
		}
	}
}

// part-2
func TestAverage(t *testing.T) {
	tests := []struct {
		input    []float64
		expected float64
		hasError bool
	}{
		{[]float64{1, 2, 3}, 2.0, false},
		{[]float64{5}, 5.0, false},
		{[]float64{}, 0, true},
	}

	for _, test := range tests {
		result, err := Average(test.input)

		if test.hasError {
			if err == nil {
				t.Errorf("Expected error for input %v, got nil", test.input)
			}
		} else {
			if err != nil {
				t.Errorf("Unexpected error for input %v: %v", test.input, err)
			} else if result != test.expected {
				t.Errorf("Expected %.2f, got %.2f", test.expected, result)
			}
		}
	}
}

func TestFindMinMax(t *testing.T) {
	tests := []struct {
		input    []int
		min      int
		max      int
		hasError bool
	}{
		{[]int{3, 1, 9}, 1, 9, false},
		{[]int{5}, 5, 5, false},
		{[]int{}, 0, 0, true},
	}
	for _, test := range tests {
		min, max, err := FindMinMax(test.input)

		if test.hasError {
			if err == nil {
				t.Errorf("Expected error for input %v, got nil", test.input)
			}
		} else {
			if err != nil {
				t.Errorf("Unexpected error for input %v: %v", test.input, err)
			} else {
				if min != test.min || max != test.max {
					t.Errorf(
						"For input %v, expected min=%d max=%d, got min=%d max=%d",
						test.input, test.min, test.max, min, max,
					)
				}
			}
		}
	}
}

func TestFilterPositive(t *testing.T) {
	tests := []struct {
		input    []int
		expected []int
	}{
		{[]int{-1, 2, -3, 4}, []int{2, 4}},
		{[]int{-5, -2}, []int{}},
		{[]int{7}, []int{7}},
		{[]int{}, []int{}},
	}

	for _, test := range tests {
		result := FilterPositive(test.input)

		if len(result) != len(test.expected) {
			t.Errorf("For input %v, expected %v, got %v", test.input, test.expected, result)
			continue
		}

		for i := range result {
			if result[i] != test.expected[i] {
				t.Errorf("For input %v, expected %v, got %v", test.input, test.expected, result)
				break
			}
		}
	}
}

// bonus
func TestMedian(t *testing.T) {
	tests := []struct {
		input    []float64
		expected float64
		hasError bool
	}{
		{[]float64{3, 1, 2}, 2.0, false},
		{[]float64{4, 1, 3, 2}, 2.5, false},
		{[]float64{}, 0, true},
	}

	for _, test := range tests {
		result, err := Median(test.input)

		if test.hasError {
			if err == nil {
				t.Errorf("Expected error for input %v, got nil", test.input)
			}
		} else {
			if err != nil {
				t.Errorf("Unexpected error for input %v: %v", test.input, err)
			} else if result != test.expected {
				t.Errorf("Expected %.2f, got %.2f", test.expected, result)
			}
		}
	}
}
