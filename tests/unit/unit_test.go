package unit

import (
	"testing"
	"time"

	"shortvideo-script-api/src/models"
	"shortvideo-script-api/src/services"
	"shortvideo-script-api/src/utils"
)

func TestCalculateRate(t *testing.T) {
	tests := []struct {
		completed int64
		total     int64
		expected  float64
	}{
		{10, 20, 0.5},
		{5, 10, 0.5},
		{0, 10, 0.0},
		{10, 0, 0.0},
	}

	for _, test := range tests {
		result := calculateRate(test.completed, test.total)
		if result != test.expected {
			t.Errorf("calculateRate(%d, %d) = %f, expected %f", test.completed, test.total, result, test.expected)
		}
	}
}

func calculateRate(completed, total int64) float64 {
	if total == 0 {
		return 0
	}
	return float64(completed) / float64(total)
}

func TestIsValidStatus(t *testing.T) {
	validStatuses := []string{
		models.StatusPending,
		models.StatusProcessing,
		models.StatusCompleted,
		models.StatusArchived,
		models.StatusRejected,
		models.StatusReviewing,
	}

	for _, status := range validStatuses {
		if !isValidStatus(status) {
			t.Errorf("Status %s should be valid", status)
		}
	}

	if isValidStatus("invalid_status") {
		t.Error("invalid_status should not be valid")
	}
}

func isValidStatus(status string) bool {
	validStatuses := []string{
		models.StatusPending,
		models.StatusProcessing,
		models.StatusCompleted,
		models.StatusArchived,
		models.StatusRejected,
		models.StatusReviewing,
	}

	for _, valid := range validStatuses {
		if status == valid {
			return true
		}
	}

	return false
}

func TestIsValidRiskLevel(t *testing.T) {
	validLevels := []string{
		models.RiskLevelLow,
		models.RiskLevelMedium,
		models.RiskLevelHigh,
		models.RiskLevelCritical,
	}

	for _, level := range validLevels {
		if !isValidRiskLevel(level) {
			t.Errorf("Risk level %s should be valid", level)
		}
	}

	if isValidRiskLevel("invalid_level") {
		t.Error("invalid_level should not be valid")
	}
}

func isValidRiskLevel(level string) bool {
	validLevels := []string{
		models.RiskLevelLow,
		models.RiskLevelMedium,
		models.RiskLevelHigh,
		models.RiskLevelCritical,
	}

	for _, valid := range validLevels {
		if level == valid {
			return true
		}
	}

	return false
}

func TestFormatDate(t *testing.T) {
	now := time.Now()
	result := utils.FormatDate(now)
	expected := now.Format("2006-01-02")

	if result != expected {
		t.Errorf("FormatDate() = %s, expected %s", result, expected)
	}
}

func TestParseDate(t *testing.T) {
	dateStr := "2026-06-01"
	result, err := utils.ParseDate(dateStr)

	if err != nil {
		t.Errorf("ParseDate() returned error: %v", err)
	}

	expected := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	if result.Year() != expected.Year() || result.Month() != expected.Month() || result.Day() != expected.Day() {
		t.Errorf("ParseDate() = %v, expected %v", result, expected)
	}
}

func TestIsOverdue(t *testing.T) {
	pastDeadline := time.Now().AddDate(0, 0, -1)
	if !utils.IsOverdue(pastDeadline) {
		t.Error("Past deadline should be overdue")
	}

	futureDeadline := time.Now().AddDate(0, 0, 10)
	if utils.IsOverdue(futureDeadline) {
		t.Error("Future deadline should not be overdue")
	}
}

func TestGetRiskLevelColor(t *testing.T) {
	tests := []struct {
		level    string
		expected string
	}{
		{models.RiskLevelLow, "green"},
		{models.RiskLevelMedium, "yellow"},
		{models.RiskLevelHigh, "orange"},
		{models.RiskLevelCritical, "red"},
		{"unknown", "gray"},
	}

	for _, test := range tests {
		result := utils.GetRiskLevelColor(test.level)
		if result != test.expected {
			t.Errorf("GetRiskLevelColor(%s) = %s, expected %s", test.level, result, test.expected)
		}
	}
}

func TestGetStatusColor(t *testing.T) {
	tests := []struct {
		status   string
		expected string
	}{
		{models.StatusPending, "gray"},
		{models.StatusProcessing, "blue"},
		{models.StatusCompleted, "green"},
		{models.StatusArchived, "purple"},
		{models.StatusRejected, "red"},
		{models.StatusReviewing, "yellow"},
		{"unknown", "gray"},
	}

	for _, test := range tests {
		result := utils.GetStatusColor(test.status)
		if result != test.expected {
			t.Errorf("GetStatusColor(%s) = %s, expected %s", test.status, result, test.expected)
		}
	}
}