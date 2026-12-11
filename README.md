# alfred-weather

An [Alfred][alfred] workflow for showing weather forecasts

![Screenshot](doc/daily.png?raw=true)

This workflow lets you access weather forecasts from several APIs:

- [Tomorrow.io][tomorrowio]
- [OpenWeather][openweather]

---

## Installation

This workflow requires Alfred 5 or later. Download the latest workflow package from the
[releases page](https://github.com/jason0x43/alfred-weather/releases) and double
click it — Alfred will take care of the rest.

## Setup

Open **Configure Workflow…** under **Weather** in Alfred’s Workflows preferences.
Choose a weather provider, enter its API key, and set a default location.
Enter a city and state or country, or a ZIP code. Weather uses the first
matching location. You can also change the units, icon set, and date and time
formats here.

- OpenWeather uses [One Call API 4.0](https://openweathermap.org/api/one-call-4)
  and requires an active One Call subscription. Enter your key in
  **OpenWeather API Key**. If you already have a One Call 3.0 subscription, you can
  keep using your existing key.
- For Tomorrow.io, enter your [Tomorrow.io API key](https://docs.tomorrow.io/reference/weather-forecast)
  in **Tomorrow.io API Key**.

If you’re upgrading from a version with `wto`, **Use Previous Settings** keeps
your saved configuration active. To manage your settings in Alfred, choose your
provider, re-enter your key and location, and select your display preferences.

OpenWeather counts current conditions, the daily forecast, and each hourly
forecast page as separate calls. A refresh with three hourly pages uses five
calls. The subscription includes 1,000 calls per day at no charge. To stay within that
allowance, set the daily limit to 1,000 in your
[OpenWeather billing settings](https://home.openweathermap.org/subscriptions).

## Usage

Use `wtr` to list the weather commands, including **refresh**.

The `wtd` keyword will show a forecast for the next several days.

![Daily forecast](doc/daily.png?raw=true)

The `wth` keyword will show a forecast for the next several hours.

![Hourly forecast](doc/hourly.png?raw=true)

In either case, you can enter a location query to get the forecast for somewhere
other than your default location.

![Name query](doc/daily_name.png?raw=true)

![ZIP query](doc/daily_zip.png?raw=true)

Actioning a day in the daily forecast will jump to an hourly forecast for that
day, if hourly data is available. Actioning the list heading will jump back to
the daily forecast.

If there are any active weather alerts, they'll show at the top of the forecast.
Actioning an alert will open more detailed information in a browser window.

If there is a newer version of the workflow available, a message will be
displayed at the top of the result list. Actioning it will open a release page
for the new version in a browser window.

![Update notice](doc/update.png?raw=true)

## Credits

Location searches use [Nominatim](https://operations.osmfoundation.org/policies/nominatim/)
and data from [OpenStreetMap contributors](https://www.openstreetmap.org/copyright).

The package includes a number of icon sets from the [Weather Underground](wund)
and from [weathericonsets.com][icons] (I'm not up to drawing weather icons yet).
Each set includes an `info.json` file that gives a short description and
provides a source URL for the icon set.

[alfred]: https://www.alfredapp.com
[icons]: https://www.weathericonsets.com
[wund]: https://www.weatherunderground.com
[openweather]: https://openweathermap.org
[tomorrowio]: https://tomorrow.io
