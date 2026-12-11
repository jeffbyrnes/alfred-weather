package main

import (
	"fmt"
	"time"

	"github.com/jason0x43/go-alfred"
)

// Alert is a weather alert (e.g., severe thunderstorm)
type alert struct {
	Description string    `json:"description"`
	Expires     time.Time `json:"expires"`
	URL         string    `json:"url"`
}

// DailyForecast represents future weather conditions
type dailyForecast struct {
	Date     time.Time
	Summary  string
	Icon     string
	HighTemp temperature
	LowTemp  temperature
	Sunrise  time.Time
	Sunset   time.Time
	Precip   int
}

// HourlyForecast represents future weather conditions
type hourlyForecast struct {
	Time         time.Time
	Summary      string
	Icon         string
	Temp         temperature
	ApparentTemp temperature
	Precip       int
}

// Int64 returns the value of the temperature in the currently configured units
// as an int64. Temperatures are assumed to be in Celsius by default
func (t temperature) Int64() int64 {
	if config.Units == unitsMetric {
		return round(float64(t))
	}
	return round(float64(t)*(9.0/5.0) + 32.0)
}

// temperature is a temperature in degrees Celsius
type temperature float64

// units identifies US or Metric units
type units string

// Weather is weather information
type Weather struct {
	Current struct {
		Summary      string
		Icon         string
		Humidity     float64
		Temp         temperature
		ApparentTemp temperature
		Time         time.Time
	}
	Daily  []dailyForecast
	Hourly []hourlyForecast
	Alerts []alert
	URL    string
}

// IsAtNight indicates whether a given time is at night
func (w *Weather) IsAtNight(t time.Time) bool {
	for i := 0; i < len(w.Daily)-1; i++ {
		sunset := w.Daily[i].Sunset
		sunrise := w.Daily[i+1].Sunrise
		if !sunset.IsZero() && !sunrise.IsZero() && t.After(sunset) && t.Before(sunrise) {
			return true
		}
	}
	return false
}

func getWeather(query string) (loc Location, weather Weather, err error) {
	if err = validateConfig(); err != nil {
		return
	}

	useDefault := query == "" || query == config.DefaultLocation
	if useDefault {
		loc = config.Location
		if config.DefaultLocation != "" {
			if cache.LocationQuery == config.DefaultLocation && cache.Location.Name != "" {
				loc = cache.Location
			} else if loc, err = resolveLocation(config.DefaultLocation); err != nil {
				return loc, weather, fmt.Errorf("check Default Location in Configure Workflow: %w", err)
			}
		}
	} else if loc, err = resolveLocation(query); err != nil {
		return
	}

	now := time.Now()
	if useDefault && cache.Location == loc && cache.LocationQuery == config.DefaultLocation &&
		cache.Service == config.Service &&
		now.Sub(cache.Time) < 5*time.Minute &&
		now.Format("2006-01-02") == cache.Time.Format("2006-01-02") {
		dlog.Printf("Using cached weather")
		return loc, cache.Weather, nil
	}

	switch config.Service {
	case serviceOpenWeather:
		service := NewOpenWeather(config.OpenWeatherKey)
		weather, err = service.Forecast(loc)
	case serviceTomorrowIo:
		service := NewTomorrowIo(config.TomorrowIoKey)
		weather, err = service.Forecast(loc)
	}

	if err == nil && useDefault {
		cache.Service = config.Service
		cache.Location = loc
		cache.LocationQuery = config.DefaultLocation
		cache.Time = time.Now()
		cache.Weather = weather
		if err := alfred.SaveJSON(cacheFile, &cache); err != nil {
			dlog.Printf("Unable to save cache: %v", err)
		}
	}

	return
}

func validateConfig() error {
	hasKey := false
	switch config.Service {
	case serviceOpenWeather:
		hasKey = config.OpenWeatherKey != ""
	case serviceTomorrowIo:
		hasKey = config.TomorrowIoKey != ""
	default:
		return fmt.Errorf("choose a weather provider in Configure Workflow")
	}

	if !hasKey {
		return fmt.Errorf("add a %s API key in Configure Workflow", config.Service)
	}

	if config.DefaultLocation == "" && config.Location.Name == "" {
		return fmt.Errorf("set a default location in Configure Workflow")
	}

	return nil
}
