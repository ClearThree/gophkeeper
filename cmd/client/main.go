package main

import (
	"log"

	"github.com/caarlos0/env/v6"
	"github.com/clearthree/gophkeeper/internal/client/config"
	"github.com/clearthree/gophkeeper/internal/client/entrypoints"
)

var (
	buildVersion = "N/A"
	buildDate    = "N/A"
)

func main() {
	log.Printf("Build version: %s", buildVersion)
	log.Printf("Build date: %s", buildDate)

	err := env.Parse(&config.Settings)
	if err != nil {
		log.Fatalf("Failed to parse environment variables: %v", err)
	}
	cmd := entrypoints.Run()
	err = cmd.Execute()
	if err != nil {
		log.Fatalf("Error executing command %f", err)
	}
	entrypoints.Close()
}
