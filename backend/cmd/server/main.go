package main

import (
	"log"

	"courseplanner/internal/database"
	"courseplanner/internal/routes"
)

func main() {
	app, err := routes.SetupRouter()
	if err != nil {
		log.Fatalf("failed to setup application: %v", err)
	}

	if err := database.Seed(); err != nil {
		log.Fatalf("failed to seed database: %v", err)
	}

	port := database.AppConfig.Port
	log.Printf("server running on http://localhost:%s", port)
	if err := app.Run(":" + port); err != nil {
		log.Fatalf("server exited with error: %v", err)
	}
}
