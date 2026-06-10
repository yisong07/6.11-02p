package handlers

import (
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"

	"shortvideo-script-api/src/schemas"
	"shortvideo-script-api/src/services"
)

type RuleConfigHandler struct {
	service *services.RuleConfigService
}

func NewRuleConfigHandler() *RuleConfigHandler {
	return &RuleConfigHandler{
		service: services.NewRuleConfigService(),
	}
}

func (h *RuleConfigHandler) Create(c echo.Context) error {
	req := new(schemas.RuleConfigCreate)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	if err := c.Validate(req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	rule, err := h.service.Create(req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusCreated, rule)
}

func (h *RuleConfigHandler) GetByID(c echo.Context) error {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid id"})
	}

	rule, err := h.service.GetByID(id)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "rule config not found"})
	}

	return c.JSON(http.StatusOK, rule)
}

func (h *RuleConfigHandler) GetByName(c echo.Context) error {
	name := c.Param("name")

	rule, err := h.service.GetByName(name)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "rule config not found"})
	}

	return c.JSON(http.StatusOK, rule)
}

func (h *RuleConfigHandler) List(c echo.Context) error {
	filter := new(schemas.RuleConfigFilter)
	if err := c.Bind(filter); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	resp, err := h.service.List(filter)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, resp)
}

func (h *RuleConfigHandler) Update(c echo.Context) error {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid id"})
	}

	req := new(schemas.RuleConfigUpdate)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	rule, err := h.service.Update(id, req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, rule)
}

func (h *RuleConfigHandler) Delete(c echo.Context) error {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid id"})
	}

	if err := h.service.Delete(id); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"message": "deleted successfully"})
}

func (h *RuleConfigHandler) GetActiveRules(c echo.Context) error {
	rules, err := h.service.GetActiveRules()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, rules)
}

type AuditSnapshotHandler struct {
	service *services.AuditSnapshotService
}

func NewAuditSnapshotHandler() *AuditSnapshotHandler {
	return &AuditSnapshotHandler{
		service: services.NewAuditSnapshotService(),
	}
}

func (h *AuditSnapshotHandler) GetByID(c echo.Context) error {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid id"})
	}

	snapshot, err := h.service.GetByID(id)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "audit snapshot not found"})
	}

	return c.JSON(http.StatusOK, snapshot)
}

func (h *AuditSnapshotHandler) List(c echo.Context) error {
	filter := new(schemas.AuditSnapshotFilter)
	if err := c.Bind(filter); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": err.Error()})
	}

	resp, err := h.service.List(filter)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, resp)
}

func (h *AuditSnapshotHandler) GetByEntity(c echo.Context) error {
	entityType := c.Param("entity_type")
	entityID, err := strconv.ParseInt(c.Param("entity_id"), 10, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid entity_id"})
	}

	snapshots, err := h.service.GetByEntity(entityType, entityID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, snapshots)
}

func (h *AuditSnapshotHandler) GetRollbackHint(c echo.Context) error {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid id"})
	}

	hint, err := h.service.GetRollbackHint(id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"rollback_hint": hint})
}

func (h *AuditSnapshotHandler) GetEntityHistory(c echo.Context) error {
	entityType := c.Param("entity_type")
	entityID, err := strconv.ParseInt(c.Param("entity_id"), 10, 64)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid entity_id"})
	}

	history, err := h.service.GetEntityHistory(entityType, entityID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]string{"history": history})
}