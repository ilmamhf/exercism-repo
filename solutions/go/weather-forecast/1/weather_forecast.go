// Package weather is a program package that can forecast the current weather condition of various cities in Goblinocus.
package weather


var (
	// CurrentCondition stores current weather condition.
	CurrentCondition string
	// CurrentLocation stores current weather location (city).
	CurrentLocation  string
)

// Forecast returns forecasted weather of related city.
func Forecast(city, condition string) string {
	CurrentLocation, CurrentCondition = city, condition
	return CurrentLocation + " - current weather condition: " + CurrentCondition
}
