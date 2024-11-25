package main

import (
	application "flame/internal/application"
	domain "flame/internal/domain"
	input "flame/internal/infrastructure/input"
)

type Reader interface {
	Read(*domain.Config)
}

func main() {
	config := domain.Config{}

	fileReader := input.NewFileReader()
	fileReader.Read(&config)

	consoleReader := input.NewConsoleReader()
	consoleReader.Read(&config)

	app := application.New()
	app.Run(config)
}
