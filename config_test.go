package main

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestLoadConfig(t *testing.T) {
	legacyPath := filepath.Join(t.TempDir(), "config.json")
	legacy := `{"Service":"OpenWeather","OpenWeatherKey":"old-key","Units":"Metric",
		"Location":{"Name":"Boston","Latitude":42.36,"Longitude":-71.06}}`
	if err := os.WriteFile(legacyPath, []byte(legacy), 0600); err != nil {
		t.Fatal(err)
	}

	t.Setenv("weather_service", legacyService)
	cfg := loadConfig(legacyPath)
	if cfg.Service != serviceOpenWeather || cfg.OpenWeatherKey != "old-key" ||
		cfg.Location.Name != "Boston" || cfg.Units != unitsMetric {
		t.Fatal("existing users should retain their legacy configuration")
	}

	t.Setenv("weather_service", serviceTomorrowIo)
	t.Setenv("openweather_api_key", "")
	t.Setenv("tomorrow_io_api_key", " new-key ")
	t.Setenv("weather_location", " Cambridge, MA ")
	t.Setenv("weather_units", "US")
	t.Setenv("weather_icons", "stellar")
	t.Setenv("weather_date_format", "2/1/2006")
	t.Setenv("weather_time_format", "3:04pm")
	cfg = loadConfig(legacyPath)
	want := configStruct{
		Service: serviceTomorrowIo, TomorrowIoKey: "new-key", DefaultLocation: "Cambridge, MA",
		Units: unitsUS, Icons: "stellar", DateFormat: "2/1/2006", TimeFormat: "3:04pm",
	}
	if cfg != want {
		t.Fatal("native configuration should use only Alfred's values")
	}

	t.Setenv("weather_service", legacyService)
	cfg = loadConfig(filepath.Join(t.TempDir(), "missing.json"))
	if cfg.Service != "" || cfg.Units != unitsUS || cfg.Icons != "grzanka" ||
		cfg.TimeFormat != defaultTimeFormat || cfg.DateFormat != defaultDateFormat {
		t.Fatal("fresh installs should use the default display settings")
	}
}

func TestDefaultLocationChange(t *testing.T) {
	originalConfig, originalCache := config, cache
	t.Cleanup(func() { config, cache = originalConfig, originalCache })
	config = configStruct{
		Service: serviceOpenWeather, OpenWeatherKey: "test-key", DefaultLocation: "Cambridge, MA",
	}
	cache.LocationQuery = config.DefaultLocation
	cache.Location = Location{Name: "Cambridge", Latitude: 42.37, Longitude: -71.11}
	cache.Service = config.Service
	cache.Time = time.Now()

	lookups := 0
	forecasts := 0
	mockOWTransport(t, func(r *http.Request) (int, string) {
		if r.URL.Host == "nominatim.openstreetmap.org" {
			lookups++
			if !strings.Contains(r.UserAgent(), "alfred-weather") {
				t.Fatal("geocoding requests should identify the workflow")
			}
			switch q := r.URL.Query().Get("q"); q {
			case "Cambridge, UK":
				return http.StatusOK, `[{"display_name":"Cambridge","lat":"52.20","lon":"0.12"}]`
			case "Unknown location":
				return http.StatusOK, `[]`
			default:
				t.Fatalf("unexpected location query %q", q)
			}
		}
		forecasts++
		if r.URL.Query().Get("lat") != "52.200000" {
			t.Fatal("forecast should use the new latitude even when the location name matches")
		}
		return http.StatusUnauthorized, `{}`
	})

	if _, _, err := getWeather(""); err != nil || lookups != 0 || forecasts != 0 {
		t.Fatalf("cached default should need no requests, got %d lookups, %d forecasts, %v", lookups, forecasts, err)
	}

	config.DefaultLocation = "Cambridge, UK"
	if loc, _, err := getWeather(""); loc.Latitude != 52.20 || lookups != 1 || forecasts != 1 ||
		err == nil || !strings.Contains(err.Error(), "HTTP 401") {
		t.Fatalf("new default should bypass cache, got %+v, %d lookups, %d forecasts, %v", loc, lookups, forecasts, err)
	}

	config.DefaultLocation = "Unknown location"
	if _, _, err := getWeather(""); err == nil || !strings.Contains(err.Error(), "no location found") || forecasts != 1 {
		t.Fatalf("unknown default should return an error without requesting a forecast, got %v", err)
	}
}
