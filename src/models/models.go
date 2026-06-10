package models

import "time"

type ScriptParagraph struct {
	ID           int64     `json:"id" db:"id"`
	Code         string    `json:"code" db:"code"`
	Name         string    `json:"name" db:"name"`
	Status       string    `json:"status" db:"status"`
	Responsible  string    `json:"responsible" db:"responsible"`
	Deadline     time.Time `json:"deadline" db:"deadline"`
	SourceChannel string   `json:"source_channel" db:"source_channel"`
	RiskLevel    string    `json:"risk_level" db:"risk_level"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time `json:"updated_at" db:"updated_at"`
}

type StoryboardCard struct {
	ID             int64     `json:"id" db:"id"`
	Code           string    `json:"code" db:"code"`
	Name           string    `json:"name" db:"name"`
	Status         string    `json:"status" db:"status"`
	Responsible    string    `json:"responsible" db:"responsible"`
	SourceChannel  string    `json:"source_channel" db:"source_channel"`
	RiskLevel      string    `json:"risk_level" db:"risk_level"`
	Conclusion     string    `json:"conclusion" db:"conclusion"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time `json:"updated_at" db:"updated_at"`
}

type Scene struct {
	ID          int64     `json:"id" db:"id"`
	Code        string    `json:"code" db:"code"`
	Name        string    `json:"name" db:"name"`
	Status      string    `json:"status" db:"status"`
	Responsible string    `json:"responsible" db:"responsible"`
	RiskLevel   string    `json:"risk_level" db:"risk_level"`
	Conclusion  string    `json:"conclusion" db:"conclusion"`
	ReviewNote  string    `json:"review_note" db:"review_note"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

type PropList struct {
	ID          int64     `json:"id" db:"id"`
	Code        string    `json:"code" db:"code"`
	Name        string    `json:"name" db:"name"`
	Status      string    `json:"status" db:"status"`
	Responsible string    `json:"responsible" db:"responsible"`
	Conclusion  string    `json:"conclusion" db:"conclusion"`
	ReviewNote  string    `json:"review_note" db:"review_note"`
	Version     int       `json:"version" db:"version"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

type ActorSchedule struct {
	ID          int64     `json:"id" db:"id"`
	Code        string    `json:"code" db:"code"`
	Name        string    `json:"name" db:"name"`
	Status      string    `json:"status" db:"status"`
	Responsible string    `json:"responsible" db:"responsible"`
	ReviewNote  string    `json:"review_note" db:"review_note"`
	Version     int       `json:"version" db:"version"`
	Amount      float64   `json:"amount" db:"amount"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

type DeliveryClip struct {
	ID          int64     `json:"id" db:"id"`
	Code        string    `json:"code" db:"code"`
	Name        string    `json:"name" db:"name"`
	Status      string    `json:"status" db:"status"`
	Responsible string    `json:"responsible" db:"responsible"`
	Version     int       `json:"version" db:"version"`
	Amount      float64   `json:"amount" db:"amount"`
	Evidence    string    `json:"evidence" db:"evidence"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

type ReshootRequest struct {
	ID          int64     `json:"id" db:"id"`
	Code        string    `json:"code" db:"code"`
	Name        string    `json:"name" db:"name"`
	Status      string    `json:"status" db:"status"`
	Responsible string    `json:"responsible" db:"responsible"`
	Amount      float64   `json:"amount" db:"amount"`
	Evidence    string    `json:"evidence" db:"evidence"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

type ShortVideoRecord struct {
	ID          int64     `json:"id" db:"id"`
	Code        string    `json:"code" db:"code"`
	Name        string    `json:"name" db:"name"`
	Status      string    `json:"status" db:"status"`
	Responsible string    `json:"responsible" db:"responsible"`
	Evidence    string    `json:"evidence" db:"evidence"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

type AuditSnapshot struct {
	ID           int64     `json:"id" db:"id"`
	EntityType   string    `json:"entity_type" db:"entity_type"`
	EntityID     int64     `json:"entity_id" db:"entity_id"`
	OldValue     string    `json:"old_value" db:"old_value"`
	NewValue     string    `json:"new_value" db:"new_value"`
	Operation    string    `json:"operation" db:"operation"`
	Reason       string    `json:"reason" db:"reason"`
	Conclusion   string    `json:"conclusion" db:"conclusion"`
	Operator     string    `json:"operator" db:"operator"`
	RollbackHint string    `json:"rollback_hint" db:"rollback_hint"`
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
}

type RuleConfig struct {
	ID          int64     `json:"id" db:"id"`
	RuleName    string    `json:"rule_name" db:"rule_name"`
	RuleType    string    `json:"rule_type" db:"rule_type"`
	Weight      float64   `json:"weight" db:"weight"`
	Threshold   float64   `json:"threshold" db:"threshold"`
	Version     int       `json:"version" db:"version"`
	Active      bool      `json:"active" db:"active"`
	StartTime   time.Time `json:"start_time" db:"start_time"`
	EndTime     time.Time `json:"end_time" db:"end_time"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

const (
	StatusPending    = "pending"
	StatusProcessing = "processing"
	StatusCompleted  = "completed"
	StatusArchived   = "archived"
	StatusRejected   = "rejected"
	StatusReviewing  = "reviewing"

	RiskLevelLow    = "low"
	RiskLevelMedium = "medium"
	RiskLevelHigh   = "high"
	RiskLevelCritical = "critical"
)
