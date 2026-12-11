package main

import (
	"os"
	"strings"

	"github.com/jason0x43/go-alfred"
)

const (
	legacyService     = "legacy"
	defaultTimeFormat = "15:04"
	defaultDateFormat = "2006-1-2"
)

type configStruct struct {
	Service         string
	OpenWeatherKey  string
	TomorrowIoKey   string
	Icons           string
	DateFormat      string
	TimeFormat      string
	DefaultLocation string
	Location        Location // Resolved coordinates from a legacy config.json.
	Units           units
}

var config configStruct

func loadConfig(legacyPath string) configStruct {
	service := configValue("weather_service")
	var cfg configStruct
	if service == "" || service == legacyService {
		var legacy configStruct
		if err := alfred.LoadJSON(legacyPath, &legacy); err == nil {
			cfg = legacy
		}
	} else {
		cfg = configStruct{
			Service:         service,
			OpenWeatherKey:  configValue("openweather_api_key"),
			TomorrowIoKey:   configValue("tomorrow_io_api_key"),
			Icons:           configValue("weather_icons"),
			DateFormat:      configValue("weather_date_format"),
			TimeFormat:      configValue("weather_time_format"),
			DefaultLocation: configValue("weather_location"),
			Units:           units(configValue("weather_units")),
		}
	}

	if cfg.TimeFormat == "" {
		cfg.TimeFormat = defaultTimeFormat
	}
	if cfg.DateFormat == "" {
		cfg.DateFormat = defaultDateFormat
	}
	if cfg.Icons == "" {
		cfg.Icons = "grzanka"
	}
	if cfg.Units == "" {
		cfg.Units = unitsUS
	}
	return cfg
}

func configValue(name string) string {
	return strings.TrimSpace(os.Getenv(name))
}
