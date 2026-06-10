package handlers

import (
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"

	"shortvideo-script-api/src/schemas"
	"shortvideo-script-api/src/services"
)

type StatisticsHandler struct {
	service *services.StatisticsService
}

func NewStatisticsHandler() *StatisticsHandler {
	return &StatisticsHandler{
		service: services.NewStatisticsService(),
	}
}

func (h *StatisticsHandler) CalculateCompletionRate(c echo.Context) error {
	req := new(schemas.CompletionRateRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	resp, err := h.service.CalculateCompletionRate(req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, resp)
}

func (h *StatisticsHandler) CalculatePriority(c echo.Context) error {
	req := new(schemas.PriorityCalculationRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	if err := c.Validate(req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	resp, err := h.service.CalculatePriority(req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, resp)
}

type AnomalyDetectionHandler struct {
	service *services.AnomalyDetectionService
}

func NewAnomalyDetectionHandler() *AnomalyDetectionHandler {
	return &AnomalyDetectionHandler{
		service: services.NewAnomalyDetectionService(),
	}
}

func (h *AnomalyDetectionHandler) DetectAnomaly(c echo.Context) error {
	req := new(schemas.AnomalyDetectionRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	if err := c.Validate(req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	resp, err := h.service.DetectAnomaly(req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, resp)
}

func (h *AnomalyDetectionHandler) CheckArchiveBlocking(c echo.Context) error {
	entityType := c.QueryParam("entity_type")
	entityID, err := strconv.ParseInt(c.QueryParam("entity_id"), 10, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid entity_id"})
	}

	isBlocked, message, err := h.service.CheckArchiveBlocking(entityType, entityID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"is_blocked": isBlocked,
		"message":    message,
	})
}

type BatchImportHandler struct {
	service *services.BatchImportService
}

func NewBatchImportHandler() *BatchImportHandler {
	return &BatchImportHandler{
		service: services.NewBatchImportService(),
	}
}

func (h *BatchImportHandler) Import(c echo.Context) error {
	req := new(schemas.BatchImportRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	if err := c.Validate(req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	resp, err := h.service.Import(req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, resp)
}