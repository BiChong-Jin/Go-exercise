//Package weather provides tools for forecasting weather.
package weather

var (
    //CurrentCondition is the weather now.
	CurrentCondition string
    //CurrentLocation is your location.
	CurrentLocation  string
)

//Forecast will give you a result of the weather in the future.
func Forecast(city, condition string) string {
	CurrentLocation, CurrentCondition = city, condition
	return CurrentLocation + " - current weather condition: " + CurrentCondition
}
