package main

import (
	"github.com/sirupsen/logrus"
	"github.com/stewyb314/jackhenry/internal/api"
	"github.com/stewyb314/jackhenry/internal/services/weather"
)

func main() {
	log := logrus.NewEntry(logrus.StandardLogger())
	w := &weather.Weather{}
	api := api.New(log, w)
	if err := api.Start(); err != nil {
		logrus.Fatalf("Failed to start server: %v", err)
	}
}