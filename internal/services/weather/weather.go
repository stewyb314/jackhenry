package weather

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type Weather struct {
}

type Forcast struct {

	Properties struct {
		Periods []struct {
			Tempature int `json:"temperature"`
		} `json:"periods"`
	} `json:"properties"`
}

// GetWeather fetches the weather data for the given latitude and longitude.
// It returns a string representation of the weather condition or an error if the request fails.	
func (w *Weather) GetWeather(lat, long float64) (string, error) {
	url, err := w.getWeatherURL(lat, long)
	if err != nil {
		return "", fmt.Errorf("get weather: %v", err)
	}
	resp, err := http.Get(url)
	if err != nil {
		return "", fmt.Errorf("get weateher: %v", err)
	}
	defer resp.Body.Close()	
	if resp.StatusCode != http.StatusOK {
		return "", nil
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read weather: %v", err)
	}
	var wData Forcast
	if err := json.Unmarshal(body, &wData); err != nil {
		return "", fmt.Errorf("unmarshal weather: %v", err)
	}
	if len(wData.Properties.Periods) == 0 {
		return "", fmt.Errorf("no weather data found")
	}
	return tempToForecast(wData.Properties.Periods[0].Tempature), nil	
}

// getWeatherURL constructs the URL to fetch weather data based on latitude and longitude.
// It returns the URL or an error if the request fails.
func (w *Weather) getWeatherURL(lat, long float64) (string, error) {
	u :=  struct {
		Properties struct {
			Forecast string `json:"forecast"`
		} `json:"properties"`
	}{}
	url := fmt.Sprintf("https://api.weather.gov/points/%v,%v", lat, long)
	resp, err := http.Get(url)
	if err != nil {
		return "", fmt.Errorf("get weather url: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("get weather url not ok: %v", resp.Status)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("read weather url: %v", err)
	}
	if err := json.Unmarshal(body, &u); err != nil {
		return "", fmt.Errorf("unmarshal weather url: %v", err)
	}

	return u.Properties.Forecast, nil
}
// tempToForecast converts a temperature in Fahrenheit to a weather condition string.
func tempToForecast(temp int) string {
	if temp < 32 {
		return "Cold"
	}	else if temp < 60 {
		return "Cool"
	} else if temp < 80 {
		return "Warm"
	} else if temp < 100 {	
		return "Hot"
	} else {
		return "Sweltering"
	}
}