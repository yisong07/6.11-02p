package handlers

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"shortvideo-script-api/src/database"
	"shortvideo-script-api/src/seed"
)

type SeedHandler struct{}

func NewSeedHandler() *SeedHandler {
	return &SeedHandler{}
}

func (h *SeedHandler) Reset(c echo.Context) error {
	if err := database.Reset("./data/shortvideo.db"); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to reset database: " + err.Error()})
	}

	if err := seed.Initialize(); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to seed data: " + err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "Database reset and seeded successfully"})
}

func (h *SeedHandler) Initialize(c echo.Context) error {
	if err := seed.Initialize(); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to initialize seed data: " + err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "Seed data initialized successfully"})
}