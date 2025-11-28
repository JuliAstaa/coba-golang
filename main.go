package main

import (
	"fmt"
	"strings"

	temperature "golang/temperature"
)

func main() {
	var from string
	var to string
	var value float64
	fmt.Println("Welcome Tto Temperature Convertion V.1")
	fmt.Println("=========================================")
	fmt.Println("Convertion for [C, F, K]")
	fmt.Print("From (C F K): ")
	fmt.Scan(&from)
	fmt.Print("To (C F K): ")
	fmt.Scan(&to)
	fmt.Print("Value: ")
	fmt.Scan(&value)

	result := temperature.TemperatureConvertion(value, from, to)
	fmt.Println("Result Convertion from", value, strings.ToUpper(from), "to", strings.ToUpper(to), result, strings.ToUpper(to))
}
