package main

import (
	"fmt"
	"log"
	"opencode-watcher/internal/config"
	"opencode-watcher/internal/database"
	"opencode-watcher/internal/features/usage"
	"os"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	if _, err := os.Stat(cfg.Database.Path); os.IsNotExist(err) {
		log.Fatalf("Opencode database not found at %s\nMake sure you have run opencode at least once.", cfg.Database.Path)
	}

	db, err := database.New(cfg.Database.Path)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	storage := usage.NewStorage(db.GetDB())
	renderer := usage.NewRenderer()
	handler := usage.NewHandler(storage, renderer)

	if err := handler.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
