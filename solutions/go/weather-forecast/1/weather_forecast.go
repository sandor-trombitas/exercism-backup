// Package weather <some description>.
package weather

// CurrentCondition: This is the current condition.
var CurrentCondition string
// CurrentLocation: This is the current location we're reporting on.
var CurrentLocation string

// Forecast: This function takes city and condition and returns a string with the location and condition .
func Forecast(city, condition string) string {
	CurrentLocation, CurrentCondition = city, condition
    
	return CurrentLocation + " - current weather condition: " + CurrentCondition
}
