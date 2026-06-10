package utils

import (
	"fmt"
	"time"
)

func GenerateCode(prefix string, id int64) string {
	return fmt.Sprintf("%s-%d-%d", prefix, time.Now().Unix(), id)
}

func FormatDate(t time.Time) string {
	return t.Format("2006-01-02")
}

func FormatDateTime(t time.Time) string {
	return t.Format("2006-01-02 15:04:05")
}

func ParseDate(s string) (time.Time, error) {
	return time.Parse("2006-01-02", s)
}

func ParseDateTime(s string) (time.Time, error) {
	return time.Parse("2006-01-02 15:04:05", s)
}

func CalculateDaysBetween(start, end time.Time) int {
	duration := end.Sub(start)
	return int(duration.Hours() / 24)
}

func IsDeadlineApproaching(deadline time.Time, thresholdDays int) bool {
	now := time.Now()
	daysUntilDeadline := CalculateDaysBetween(now, deadline)
	return daysUntilDeadline <= thresholdDays && daysUntilDeadline > 0
}

func IsOverdue(deadline time.Time) bool {
	return time.Now().After(deadline)
}

func GetRiskLevelColor(riskLevel string) string {
	switch riskLevel {
	case "low":
		return "green"
	case "medium":
		return "yellow"
	case "high":
		return "orange"
	case "critical":
		return "red"
	default:
		return "gray"
	}
}

func GetStatusColor(status string) string {
	switch status {
	case "pending":
		return "gray"
	case "processing":
		return "blue"
	case "completed":
		return "green"
	case "archived":
		return "purple"
	case "rejected":
		return "red"
	case "reviewing":
		return "yellow"
	default:
		return "gray"
	}
}