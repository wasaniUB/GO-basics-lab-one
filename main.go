package main

import (
	"fmt"
)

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

func main() {

}
