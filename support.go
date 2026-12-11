package main

import (
	"net/http"
	"os"
	"path"
	"strings"
)

const (
	unitsUS     units = "US"
	unitsMetric units = "Metric"

	serviceOpenWeather = "OpenWeather"
	serviceTomorrowIo  = "Tomorrow.io"
)

func round(val float64) int64 {
	return int64(val + 0.5)
}

// Location is a named location
type Location struct {
	Latitude  float64
	Longitude float64
	ShortName string
	Name      string
}

// Service is a forecasting service
type Service interface {
	About() string
	Forecast(Location, map[string]string) (Weather, error)
}

var client = &http.Client{}

func getIconFile(name string) string {
	if name == "" {
		return "unknown.png"
	}
	icon := path.Join("icons", config.Icons, name+".png")
	if _, err := os.Stat(icon); err != nil {
		if strings.HasPrefix(name, "nt_") {
			return path.Join("icons", config.Icons, name[3:]+".png")
		}
	}
	return icon
}
