build:
	go build -o bin/weather-service ./cmd/server/main.go

run: build
	./bin/weather-service