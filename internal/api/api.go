package api

import (
	"net/http"
	"strconv"

	"github.com/sirupsen/logrus"
)

type Api struct {
	log *logrus.Entry
	weather weatherer
}

type weatherer interface {
	GetWeather(float64, float64) (string, error)
}

func New(log *logrus.Entry, w weatherer) *Api {
	return &Api{
		log: log,
		weather: w,
	}
}
func (a *Api) forecastHandler(w http.ResponseWriter, r *http.Request) {

	values := r.URL.Query()
	lat, err := strconv.ParseFloat(values.Get("lat"), 64)
	if err != nil {
		http.Error(w, "Invalid latitude", http.StatusBadRequest)
		return
	}
	long, err := strconv.ParseFloat(values.Get("long"), 64)
	if err != nil {
		http.Error(w, "Invalid longitude", http.StatusBadRequest)
		return
	}

	a.log.Infof("Fetching weather for lat: %f, long: %f", lat, long)
	weatherData, err := a.weather.GetWeather(lat, long)
	if err != nil {
		a.log.Errorf("Error fetching weather: %v", err)
		http.Error(w, "Failed to fetch weather data", http.StatusInternalServerError)
		return
	}

	a.log.Infof("Weather data retrieved successfully: %s", weatherData)
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(weatherData))
}

// Start initializes the API server and starts listening for requests.
// It sets up the routes and handles incoming requests.
func (a *Api) Start() error{
	http.HandleFunc("GET /forecast", a.forecastHandler)
    return http.ListenAndServe(":8080", nil)
}