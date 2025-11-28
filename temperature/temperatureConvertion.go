package temperature

import "strings"

func toCelcius(value float64, from string) float64 {
	switch strings.ToUpper(from) {
	case "C":
		return value
	case "K":
		return value - 273.15
	case "F":
		return (value - 32) * 5 / 9
	}

	return value
}

func fromCelcius(c float64, to string) float64 {
	switch strings.ToUpper(to) {
	case "C":
		return c
	case "K":
		return c + 273.15
	case "F":
		return (c * 9 / 5) + 32
	}

	return c
}

func TemperatureConvertion(value float64, from string, to string) float64 {
	if strings.EqualFold(from, to) {
		return value
	}

	c := toCelcius(value, from)
	return fromCelcius(c, to)
}
