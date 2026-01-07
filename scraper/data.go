package scraper

import "fmt"

type WeatherPeriodData struct {
	Time string
	Data *WeatherData
}

func (wpd *WeatherPeriodData) String() string {
	return fmt.Sprintf("Time: %s, Data: %+v", wpd.Time, wpd.Data)
}

type WeatherData struct {
	Description              string
	Temperature              string
	FeelsLike                string
	Pressure                 string
	Humidity                 string
	Wind                     string
	PrecipitationProbability string
}

func (wd *WeatherData) String() string {
	return fmt.Sprintf("Description: %s, Temperature: %s, FeelsLike: %s, Pressure: %s, Humidity: %s, Wind: %s, PrecipitationProbability: %s",
		wd.Description, wd.Temperature, wd.FeelsLike, wd.Pressure, wd.Humidity, wd.Wind, wd.PrecipitationProbability)
}

func (wd *WeatherData) SetByIndex(index int, value string) {
	switch index {
	case Description:
		wd.Description = value
	case Temperature:
		wd.Temperature = value
	case FeelsLike:
		wd.FeelsLike = value
	case Pressure:
		wd.Pressure = value
	case Humidity:
		wd.Humidity = value
	case Wind:
		wd.Wind = value
	case PrecipitationProbability:
		wd.PrecipitationProbability = value
	}
}
