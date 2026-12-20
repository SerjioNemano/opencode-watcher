package main

import (
	"fmt"
	"log"
	"opencode-watcher/internal/config"
	"opencode-watcher/internal/database"
	"opencode-watcher/internal/features/projects"
	"opencode-watcher/internal/features/usage"
	"opencode-watcher/internal/navigation"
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

	nav := navigation.NewNavigator()

	usageRepo := usage.NewRepository(db.GetDB())
	usageRenderer := usage.NewRenderer()
	usageHandler := usage.NewHandler(usageRepo, usageRenderer)

	projectsRepo := projects.NewRepository(db.GetDB())
	projectsRenderer := projects.NewRenderer()
	projectsHandler := projects.NewHandler(projectsRepo, projectsRenderer, cfg.UI.MaxProjects)

	nav.Register(navigation.ScreenProjects, projectsHandler.Execute)

	if err := usageHandler.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error showing usage report: %v\n", err)
	}
	fmt.Println()

	if err := nav.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
