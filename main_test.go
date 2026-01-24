package main

import (
	"testing"
)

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
