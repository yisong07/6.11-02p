package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"

	"shortvideo-script-api/src/database"
	"shortvideo-script-api/src/routers"
	"shortvideo-script-api/src/seed"
)

func setupTestServer() (*echo.Echo, error) {
	if err := database.Init("./data/test.db"); err != nil {
		return nil, err
	}
	if err := seed.Initialize(); err != nil {
		return nil, err
	}

	e := echo.New()
	routers.SetupRouter(e)
	return e, nil
}

func TestScriptParagraphAPI(t *testing.T) {
	e, err := setupTestServer()
	if err != nil {
		t.Fatalf("Failed to setup test server: %v", err)
	}

	reqBody := map[string]interface{}{
		"code":           "SP-TEST-001",
		"name":           "测试脚本段落",
		"status":         "pending",
		"responsible":    "测试负责人",
		"deadline":       "2026-06-01",
		"source_channel": "测试渠道",
		"risk_level":     "low",
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/script-paragraphs", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Errorf("Expected status 201, got %d", rec.Code)
	}

	var resp map[string]interface{}
	json.Unmarshal(rec.Body.Bytes(), &resp)
	if resp["code"] != "SP-TEST-001" {
		t.Errorf("Expected code SP-TEST-001, got %s", resp["code"])
	}
}

func TestStoryboardCardAPI(t *testing.T) {
	e, err := setupTestServer()
	if err != nil {
		t.Fatalf("Failed to setup test server: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/storyboard-cards", nil)
	rec := httptest.NewRecorder()

	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", rec.Code)
	}
}

func TestCompletionRateAPI(t *testing.T) {
	e, err := setupTestServer()
	if err != nil {
		t.Fatalf("Failed to setup test server: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/statistics/completion-rate", nil)
	rec := httptest.NewRecorder()

	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", rec.Code)
	}

	var resp map[string]interface{}
	json.Unmarshal(rec.Body.Bytes(), &resp)

	if resp["overall_rate"] == nil {
		t.Error("Expected overall_rate in response")
	}

	if resp["explanation"] == nil {
		t.Error("Expected explanation in response")
	}
}

func TestAnomalyDetectionAPI(t *testing.T) {
	e, err := setupTestServer()
	if err != nil {
		t.Fatalf("Failed to setup test server: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/anomaly/detect?entity_type=prop_list&threshold=0.3", nil)
	rec := httptest.NewRecorder()

	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", rec.Code)
	}

	var resp map[string]interface{}
	json.Unmarshal(rec.Body.Bytes(), &resp)

	if resp["has_anomaly"] == nil {
		t.Error("Expected has_anomaly in response")
	}
}

func TestBatchImportAPI(t *testing.T) {
	e, err := setupTestServer()
	if err != nil {
		t.Fatalf("Failed to setup test server: %v", err)
	}

	reqBody := map[string]interface{}{
		"entity_type": "script_paragraph",
		"items": []map[string]interface{}{
			{
				"code":           "SP-BATCH-001",
				"name":           "批量导入测试",
				"status":         "pending",
				"responsible":    "批量负责人",
				"deadline":       "2026-06-15",
				"source_channel": "批量渠道",
				"risk_level":     "low",
			},
		},
	}
	body, _ := json.Marshal(reqBody)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/batch/import", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", rec.Code)
	}

	var resp map[string]interface{}
	json.Unmarshal(rec.Body.Bytes(), &resp)

	if resp["total"] != 1 {
		t.Errorf("Expected total 1, got %v", resp["total"])
	}
}

func TestRuleConfigAPI(t *testing.T) {
	e, err := setupTestServer()
	if err != nil {
		t.Fatalf("Failed to setup test server: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/rules/active", nil)
	rec := httptest.NewRecorder()

	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", rec.Code)
	}
}

func TestAuditSnapshotAPI(t *testing.T) {
	e, err := setupTestServer()
	if err != nil {
		t.Fatalf("Failed to setup test server: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/v1/audit", nil)
	rec := httptest.NewRecorder()

	e.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", rec.Code)
	}
}