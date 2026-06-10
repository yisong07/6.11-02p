package schemas

import "time"

type PaginationParams struct {
	Page    int    `query:"page" json:"page"`
	Limit   int    `query:"limit" json:"limit"`
	Offset  int    `query:"offset" json:"offset"`
	SortBy  string `query:"sort_by" json:"sort_by"`
	SortDir string `query:"sort_dir" json:"sort_dir"`
}

type PaginatedResponse struct {
	Data       interface{} `json:"data"`
	Total      int64       `json:"total"`
	Page       int         `json:"page"`
	Limit      int         `json:"limit"`
	TotalPages int         `json:"total_pages"`
}

type ScriptParagraphCreate struct {
	Code          string    `json:"code" validate:"required"`
	Name          string    `json:"name" validate:"required"`
	Status        string    `json:"status" validate:"required,oneof=pending processing completed archived rejected reviewing"`
	Responsible   string    `json:"responsible" validate:"required"`
	Deadline      time.Time `json:"deadline" validate:"required"`
	SourceChannel string    `json:"source_channel" validate:"required"`
	RiskLevel     string    `json:"risk_level" validate:"required,oneof=low medium high critical"`
}

type ScriptParagraphUpdate struct {
	Name          string    `json:"name"`
	Status        string    `json:"status" validate:"omitempty,oneof=pending processing completed archived rejected reviewing"`
	Responsible   string    `json:"responsible"`
	Deadline      time.Time `json:"deadline"`
	SourceChannel string    `json:"source_channel"`
	RiskLevel     string    `json:"risk_level" validate:"omitempty,oneof=low medium high critical"`
}

type ScriptParagraphFilter struct {
	PaginationParams
	Status       string `query:"status"`
	Responsible  string `query:"responsible"`
	RiskLevel    string `query:"risk_level"`
	SourceChannel string `query:"source_channel"`
	StartDate    string `query:"start_date"`
	EndDate      string `query:"end_date"`
}

type StoryboardCardCreate struct {
	Code          string `json:"code" validate:"required"`
	Name          string `json:"name" validate:"required"`
	Status        string `json:"status" validate:"required,oneof=pending processing completed archived rejected reviewing"`
	Responsible   string `json:"responsible" validate:"required"`
	SourceChannel string `json:"source_channel" validate:"required"`
	RiskLevel     string `json:"risk_level" validate:"required,oneof=low medium high critical"`
	Conclusion    string `json:"conclusion"`
}

type StoryboardCardUpdate struct {
	Name          string `json:"name"`
	Status        string `json:"status" validate:"omitempty,oneof=pending processing completed archived rejected reviewing"`
	Responsible   string `json:"responsible"`
	SourceChannel string `json:"source_channel"`
	RiskLevel     string `json:"risk_level" validate:"omitempty,oneof=low medium high critical"`
	Conclusion    string `json:"conclusion"`
}

type StoryboardCardFilter struct {
	PaginationParams
	Status        string `query:"status"`
	Responsible   string `query:"responsible"`
	RiskLevel     string `query:"risk_level"`
	SourceChannel string `query:"source_channel"`
}

type SceneCreate struct {
	Code        string `json:"code" validate:"required"`
	Name        string `json:"name" validate:"required"`
	Status      string `json:"status" validate:"required,oneof=pending processing completed archived rejected reviewing"`
	Responsible string `json:"responsible" validate:"required"`
	RiskLevel   string `json:"risk_level" validate:"required,oneof=low medium high critical"`
	Conclusion  string `json:"conclusion"`
	ReviewNote  string `json:"review_note"`
}

type SceneUpdate struct {
	Name        string `json:"name"`
	Status      string `json:"status" validate:"omitempty,oneof=pending processing completed archived rejected reviewing"`
	Responsible string `json:"responsible"`
	RiskLevel   string `json:"risk_level" validate:"omitempty,oneof=low medium high critical"`
	Conclusion  string `json:"conclusion"`
	ReviewNote  string `json:"review_note"`
}

type SceneFilter struct {
	PaginationParams
	Status      string `query:"status"`
	Responsible string `query:"responsible"`
	RiskLevel   string `query:"risk_level"`
}

type PropListCreate struct {
	Code        string `json:"code" validate:"required"`
	Name        string `json:"name" validate:"required"`
	Status      string `json:"status" validate:"required,oneof=pending processing completed archived rejected reviewing"`
	Responsible string `json:"responsible" validate:"required"`
	Conclusion  string `json:"conclusion"`
	ReviewNote  string `json:"review_note"`
	Version     int    `json:"version"`
}

type PropListUpdate struct {
	Name        string `json:"name"`
	Status      string `json:"status" validate:"omitempty,oneof=pending processing completed archived rejected reviewing"`
	Responsible string `json:"responsible"`
	Conclusion  string `json:"conclusion"`
	ReviewNote  string `json:"review_note"`
	Version     int    `json:"version"`
}

type PropListFilter struct {
	PaginationParams
	Status      string `query:"status"`
	Responsible string `query:"responsible"`
}

type ActorScheduleCreate struct {
	Code        string  `json:"code" validate:"required"`
	Name        string  `json:"name" validate:"required"`
	Status      string  `json:"status" validate:"required,oneof=pending processing completed archived rejected reviewing"`
	Responsible string  `json:"responsible" validate:"required"`
	ReviewNote  string  `json:"review_note"`
	Version     int     `json:"version"`
	Amount      float64 `json:"amount"`
}

type ActorScheduleUpdate struct {
	Name        string  `json:"name"`
	Status      string  `json:"status" validate:"omitempty,oneof=pending processing completed archived rejected reviewing"`
	Responsible string  `json:"responsible"`
	ReviewNote  string  `json:"review_note"`
	Version     int     `json:"version"`
	Amount      float64 `json:"amount"`
}

type ActorScheduleFilter struct {
	PaginationParams
	Status      string `query:"status"`
	Responsible string `query:"responsible"`
}

type DeliveryClipCreate struct {
	Code        string  `json:"code" validate:"required"`
	Name        string  `json:"name" validate:"required"`
	Status      string  `json:"status" validate:"required,oneof=pending processing completed archived rejected reviewing"`
	Responsible string  `json:"responsible" validate:"required"`
	Version     int     `json:"version"`
	Amount      float64 `json:"amount"`
	Evidence    string  `json:"evidence"`
}

type DeliveryClipUpdate struct {
	Name        string  `json:"name"`
	Status      string  `json:"status" validate:"omitempty,oneof=pending processing completed archived rejected reviewing"`
	Responsible string  `json:"responsible"`
	Version     int     `json:"version"`
	Amount      float64 `json:"amount"`
	Evidence    string  `json:"evidence"`
}

type DeliveryClipFilter struct {
	PaginationParams
	Status      string `query:"status"`
	Responsible string `query:"responsible"`
}

type ReshootRequestCreate struct {
	Code        string  `json:"code" validate:"required"`
	Name        string  `json:"name" validate:"required"`
	Status      string  `json:"status" validate:"required,oneof=pending processing completed archived rejected reviewing"`
	Responsible string  `json:"responsible" validate:"required"`
	Amount      float64 `json:"amount"`
	Evidence    string  `json:"evidence"`
}

type ReshootRequestUpdate struct {
	Name        string  `json:"name"`
	Status      string  `json:"status" validate:"omitempty,oneof=pending processing completed archived rejected reviewing"`
	Responsible string  `json:"responsible"`
	Amount      float64 `json:"amount"`
	Evidence    string  `json:"evidence"`
}

type ReshootRequestFilter struct {
	PaginationParams
	Status      string `query:"status"`
	Responsible string `query:"responsible"`
}

type ShortVideoRecordCreate struct {
	Code        string `json:"code" validate:"required"`
	Name        string `json:"name" validate:"required"`
	Status      string `json:"status" validate:"required,oneof=pending processing completed archived rejected reviewing"`
	Responsible string `json:"responsible" validate:"required"`
	Evidence    string `json:"evidence"`
}

type ShortVideoRecordUpdate struct {
	Name        string `json:"name"`
	Status      string `json:"status" validate:"omitempty,oneof=pending processing completed archived rejected reviewing"`
	Responsible string `json:"responsible"`
	Evidence    string `json:"evidence"`
}

type ShortVideoRecordFilter struct {
	PaginationParams
	Status      string `query:"status"`
	Responsible string `query:"responsible"`
}

type BatchImportRequest struct {
	EntityType string                   `json:"entity_type" validate:"required"`
	Items      []map[string]interface{} `json:"items" validate:"required,min=1"`
}

type BatchImportResult struct {
	Total     int                        `json:"total"`
	Success   int                        `json:"success"`
	Failed    int                        `json:"failed"`
	Errors    []BatchImportError         `json:"errors"`
	Warnings  []BatchImportWarning       `json:"warnings"`
	Conflicts []BatchImportConflict      `json:"conflicts"`
}

type BatchImportError struct {
	Index   int    `json:"index"`
	Field   string `json:"field"`
	Message string `json:"message"`
}

type BatchImportWarning struct {
	Index   int    `json:"index"`
	Field   string `json:"field"`
	Message string `json:"message"`
}

type BatchImportConflict struct {
	Index      int    `json:"index"`
	Type       string `json:"type"`
	Field      string `json:"field"`
	Message    string `json:"message"`
	Suggestion string `json:"suggestion"`
}

type CompletionRateRequest struct {
	Responsible string `query:"responsible"`
	BatchCode   string `query:"batch_code"`
	Status      string `query:"status"`
	Channel     string `query:"channel"`
	StartDate   string `query:"start_date"`
	EndDate     string `query:"end_date"`
}

type CompletionRateResponse struct {
	OverallRate            float64                    `json:"overall_rate"`
	ScriptParagraphRate     float64                    `json:"script_paragraph_rate"`
	StoryboardCardRate      float64                    `json:"storyboard_card_rate"`
	SceneRate               float64                    `json:"scene_rate"`
	PropListRate            float64                    `json:"prop_list_rate"`
	HistoricalAnomalyRate   float64                    `json:"historical_anomaly_rate"`
	Breakdown               []CompletionRateBreakdown  `json:"breakdown"`
	Explanation             string                     `json:"explanation"`
	RiskScore               float64                    `json:"risk_score"`
	Priority                int                        `json:"priority"`
	PriorityColor           string                     `json:"priority_color"`
	SLACountdown            int                        `json:"sla_countdown"`
}

type CompletionRateBreakdown struct {
	Category       string  `json:"category"`
	Total          int64   `json:"total"`
	Completed      int64   `json:"completed"`
	Rate           float64 `json:"rate"`
	Weight         float64 `json:"weight"`
	Contribution   float64 `json:"contribution"`
	AnomalyCount   int64   `json:"anomaly_count"`
}

type AnomalyDetectionRequest struct {
	EntityType string `query:"entity_type" validate:"required"`
	EntityID   int64  `query:"entity_id"`
	Threshold  float64 `query:"threshold"`
	TimeWindow string `query:"time_window"`
}

type AnomalyDetectionResponse struct {
	HasAnomaly        bool                     `json:"has_anomaly"`
	AnomalyType       string                   `json:"anomaly_type"`
	Severity          string                   `json:"severity"`
	ResponsibleObject string                  `json:"responsible_object"`
	ImpactScope       []string                 `json:"impact_scope"`
	SuggestedAction   string                   `json:"suggested_action"`
	Deadline          string                   `json:"deadline"`
	Explanation       string                   `json:"explanation"`
	RelatedEntities   []RelatedEntity          `json:"related_entities"`
}

type RelatedEntity struct {
	EntityType string `json:"entity_type"`
	EntityID   int64  `json:"entity_id"`
	EntityCode string `json:"entity_code"`
	Relation   string `json:"relation"`
}

type RuleConfigCreate struct {
	RuleName  string    `json:"rule_name" validate:"required"`
	RuleType  string    `json:"rule_type" validate:"required"`
	Weight    float64   `json:"weight"`
	Threshold float64   `json:"threshold"`
	Version   int       `json:"version"`
	Active    bool      `json:"active"`
	StartTime time.Time `json:"start_time"`
	EndTime   time.Time `json:"end_time"`
}

type RuleConfigUpdate struct {
	RuleName  string    `json:"rule_name"`
	RuleType  string    `json:"rule_type"`
	Weight    float64   `json:"weight"`
	Threshold float64   `json:"threshold"`
	Version   int       `json:"version"`
	Active    bool      `json:"active"`
	StartTime time.Time `json:"start_time"`
	EndTime   time.Time `json:"end_time"`
}

type RuleConfigFilter struct {
	PaginationParams
	RuleName string `query:"rule_name"`
	RuleType string `query:"rule_type"`
	Active   *bool  `query:"active"`
}

type AuditSnapshotFilter struct {
	PaginationParams
	EntityType string `query:"entity_type"`
	EntityID   int64  `query:"entity_id"`
	Operation  string `query:"operation"`
	Operator   string `query:"operator"`
	StartDate  string `query:"start_date"`
	EndDate    string `query:"end_date"`
}

type StatusTransitionRequest struct {
	EntityType string `json:"entity_type" validate:"required"`
	EntityID   int64  `json:"entity_id" validate:"required"`
	NewStatus  string `json:"new_status" validate:"required"`
	Reason     string `json:"reason"`
	Operator   string `json:"operator" validate:"required"`
}

type StatusTransitionResponse struct {
	Success       bool   `json:"success"`
	OldStatus     string `json:"old_status"`
	NewStatus     string `json:"new_status"`
	Message       string `json:"message"`
	SnapshotID    int64  `json:"snapshot_id"`
}

type SplitStoryboardRequest struct {
	ScriptParagraphID int64  `json:"script_paragraph_id" validate:"required"`
	Operator          string `json:"operator" validate:"required"`
	Reason            string `json:"reason"`
}

type SplitStoryboardResponse struct {
	Success        bool                    `json:"success"`
	CreatedCards   []StoryboardCardResult  `json:"created_cards"`
	SnapshotID     int64                   `json:"snapshot_id"`
	Explanation    string                  `json:"explanation"`
}

type StoryboardCardResult struct {
	ID   int64  `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

type PriorityCalculationRequest struct {
	EntityType string `query:"entity_type" validate:"required"`
	EntityID   int64  `query:"entity_id" validate:"required"`
}

type PriorityCalculationResponse struct {
	EntityID         int64   `json:"entity_id"`
	EntityType       string  `json:"entity_type"`
	Priority         int     `json:"priority"`
	PriorityColor    string  `json:"priority_color"`
	SLACountdown     int     `json:"sla_countdown"`
	CompletionRate   float64 `json:"completion_rate"`
	ReshootRate      float64 `json:"reshoot_rate"`
	OnTimeRate       float64 `json:"on_time_rate"`
	CloseDuration    int     `json:"close_duration"`
	Explanation      string  `json:"explanation"`
}