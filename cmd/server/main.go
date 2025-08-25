package main

import (
	"fmt"
	"log"

	"github.com/caarlos0/env/v6"
	"github.com/clearthree/gophkeeper/internal/server/config"
	"github.com/clearthree/gophkeeper/internal/server/entrypoints"
)

var (
	buildVersion = "N/A"
	buildCommit  = "N/A"
	buildDate    = "N/A"
)

func main() {
	log.Printf("Build version: %s", buildVersion)
	log.Printf("Build date: %s", buildDate)
	log.Printf("Build commit: %s", buildCommit)
	config.ParseFlags()
	err := env.Parse(&config.Settings)
	if err != nil {
		fmt.Println("parsing env variables was not successful: ", err)
	}
	config.Settings.Sanitize()
	if err = entrypoints.Run(); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
