package cmd

import (
	"fmt"
	"log"
	"os"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	"shortvideo-script-api/src/config"
	"shortvideo-script-api/src/database"
	"shortvideo-script-api/src/handlers"
	"shortvideo-script-api/src/routers"
	"shortvideo-script-api/src/seed"
	"shortvideo-script-api/src/validators"
)

func main() {
	cfg := config.Load()

	if err := database.Init(cfg.DatabasePath); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	if len(os.Args) > 1 && os.Args[1] == "seed" {
		if err := seed.Initialize(); err != nil {
			log.Fatalf("Failed to seed data: %v", err)
		}
		fmt.Println("Seed data initialized successfully")
		return
	}

	if len(os.Args) > 1 && os.Args[1] == "reset" {
		if err := database.Reset(cfg.DatabasePath); err != nil {
			log.Fatalf("Failed to reset database: %v", err)
		}
		if err := seed.Initialize(); err != nil {
			log.Fatalf("Failed to seed data: %v", err)
		}
		fmt.Println("Database reset and seed data initialized successfully")
		return
	}

	e := echo.New()

	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())

	validators.SetupValidator(e)

	routers.SetupRouter(e)

	seedHandler := handlers.NewSeedHandler()
	e.POST("/api/v1/seed/reset", seedHandler.Reset)

	fmt.Printf("Server starting on port %s...\n", cfg.ServerPort)
	if err := e.Start(":" + cfg.ServerPort); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}