package services

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"shortvideo-script-api/src/database"
	"shortvideo-script-api/src/models"
	"shortvideo-script-api/src/repositories"
	"shortvideo-script-api/src/schemas"
)

type BatchImportService struct {
	scriptRepo      *repositories.ScriptParagraphRepository
	storyboardRepo  *repositories.StoryboardCardRepository
	sceneRepo       *repositories.SceneRepository
	propRepo        *repositories.PropListRepository
	actorRepo       *repositories.ActorScheduleRepository
	deliveryRepo    *repositories.DeliveryClipRepository
	reshootRepo     *repositories.ReshootRequestRepository
	videoRepo       *repositories.ShortVideoRecordRepository
	auditRepo       *repositories.AuditSnapshotRepository
	anomalyService  *AnomalyDetectionService
}

func NewBatchImportService() *BatchImportService {
	return &BatchImportService{
		scriptRepo:     repositories.NewScriptParagraphRepository(database.DB),
		storyboardRepo: repositories.NewStoryboardCardRepository(database.DB),
		sceneRepo:      repositories.NewSceneRepository(database.DB),
		propRepo:       repositories.NewPropListRepository(database.DB),
		actorRepo:      repositories.NewActorScheduleRepository(database.DB),
		deliveryRepo:   repositories.NewDeliveryClipRepository(database.DB),
		reshootRepo:    repositories.NewReshootRequestRepository(database.DB),
		videoRepo:      repositories.NewShortVideoRecordRepository(database.DB),
		auditRepo:      repositories.NewAuditSnapshotRepository(database.DB),
		anomalyService: NewAnomalyDetectionService(),
	}
}

func (s *BatchImportService) Import(req *schemas.BatchImportRequest) (*schemas.BatchImportResult, error) {
	result := &schemas.BatchImportResult{
		Total:     len(req.Items),
		Success:   0,
		Failed:    0,
		Errors:    []schemas.BatchImportError{},
		Warnings:  []schemas.BatchImportWarning{},
		Conflicts: []schemas.BatchImportConflict{},
	}

	for i, item := range req.Items {
		err := s.validateAndImportItem(req.EntityType, item, i, result)
		if err != nil {
			result.Failed++
			result.Errors = append(result.Errors, schemas.BatchImportError{
				Index:   i,
				Field:   "general",
				Message: err.Error(),
			})
		} else {
			result.Success++
		}
	}

	return result, nil
}

func (s *BatchImportService) validateAndImportItem(entityType string, item map[string]interface{}, index int, result *schemas.BatchImportResult) error {
	code, ok := item["code"].(string)
	if !ok || code == "" {
		return errors.New("code is required")
	}

	name, ok := item["name"].(string)
	if !ok || name == "" {
		return errors.New("name is required")
	}

	status, ok := item["status"].(string)
	if !ok || status == "" {
		status = models.StatusPending
	}

	if !s.isValidStatus(status) {
		return fmt.Errorf("invalid status: %s", status)
	}

	responsible, ok := item["responsible"].(string)
	if !ok || responsible == "" {
		return errors.New("responsible is required")
	}

	switch entityType {
	case "script_paragraph":
		return s.importScriptParagraph(item, index, result)
	case "storyboard_card":
		return s.importStoryboardCard(item, index, result)
	case "scene":
		return s.importScene(item, index, result)
	case "prop_list":
		return s.importPropList(item, index, result)
	case "actor_schedule":
		return s.importActorSchedule(item, index, result)
	case "delivery_clip":
		return s.importDeliveryClip(item, index, result)
	case "reshoot_request":
		return s.importReshootRequest(item, index, result)
	case "short_video_record":
		return s.importShortVideoRecord(item, index, result)
	default:
		return fmt.Errorf("unsupported entity type: %s", entityType)
	}
}

func (s *BatchImportService) importScriptParagraph(item map[string]interface{}, index int, result *schemas.BatchImportResult) error {
	code := item["code"].(string)

	existing, _ := s.scriptRepo.GetByCode(code)
	if existing != nil {
		result.Conflicts = append(result.Conflicts, schemas.BatchImportConflict{
			Index:      index,
			Type:       "duplicate",
			Field:      "code",
			Message:    fmt.Sprintf("Script paragraph with code %s already exists", code),
			Suggestion: "使用不同的编号或更新现有记录",
		})
		return fmt.Errorf("duplicate code: %s", code)
	}

	deadlineStr, ok := item["deadline"].(string)
	if !ok {
		return errors.New("deadline is required")
	}
	deadline, err := time.Parse("2006-01-02", deadlineStr)
	if err != nil {
		return fmt.Errorf("invalid deadline format: %s", deadlineStr)
	}

	sourceChannel, ok := item["source_channel"].(string)
	if !ok || sourceChannel == "" {
		result.Warnings = append(result.Warnings, schemas.BatchImportWarning{
			Index:   index,
			Field:   "source_channel",
			Message: "source_channel is empty, using default",
		})
		sourceChannel = "internal"
	}

	riskLevel, ok := item["risk_level"].(string)
	if !ok || riskLevel == "" {
		riskLevel = models.RiskLevelLow
	}

	if !s.isValidRiskLevel(riskLevel) {
		return fmt.Errorf("invalid risk_level: %s", riskLevel)
	}

	p := &models.ScriptParagraph{
		Code:          code,
		Name:          item["name"].(string),
		Status:        item["status"].(string),
		Responsible:   item["responsible"].(string),
		Deadline:      deadline,
		SourceChannel: sourceChannel,
		RiskLevel:     riskLevel,
	}

	return s.scriptRepo.Create(p)
}

func (s *BatchImportService) importStoryboardCard(item map[string]interface{}, index int, result *schemas.BatchImportResult) error {
	code := item["code"].(string)

	existing, _ := s.storyboardRepo.GetByCode(code)
	if existing != nil {
		result.Conflicts = append(result.Conflicts, schemas.BatchImportConflict{
			Index:      index,
			Type:       "duplicate",
			Field:      "code",
			Message:    fmt.Sprintf("Storyboard card with code %s already exists", code),
			Suggestion: "使用不同的编号或更新现有记录",
		})
		return fmt.Errorf("duplicate code: %s", code)
	}

	sourceChannel, ok := item["source_channel"].(string)
	if !ok || sourceChannel == "" {
		sourceChannel = "internal"
	}

	riskLevel, ok := item["risk_level"].(string)
	if !ok || riskLevel == "" {
		riskLevel = models.RiskLevelLow
	}

	card := &models.StoryboardCard{
		Code:          code,
		Name:          item["name"].(string),
		Status:        item["status"].(string),
		Responsible:   item["responsible"].(string),
		SourceChannel: sourceChannel,
		RiskLevel:     riskLevel,
		Conclusion:    getStringOrEmpty(item, "conclusion"),
	}

	return s.storyboardRepo.Create(card)
}

func (s *BatchImportService) importScene(item map[string]interface{}, index int, result *schemas.BatchImportResult) error {
	code := item["code"].(string)

	existing, _ := s.sceneRepo.GetByCode(code)
	if existing != nil {
		result.Conflicts = append(result.Conflicts, schemas.BatchImportConflict{
			Index:      index,
			Type:       "duplicate",
			Field:      "code",
			Message:    fmt.Sprintf("Scene with code %s already exists", code),
			Suggestion: "使用不同的编号或更新现有记录",
		})
		return fmt.Errorf("duplicate code: %s", code)
	}

	riskLevel, ok := item["risk_level"].(string)
	if !ok || riskLevel == "" {
		riskLevel = models.RiskLevelLow
	}

	scene := &models.Scene{
		Code:        code,
		Name:        item["name"].(string),
		Status:      item["status"].(string),
		Responsible: item["responsible"].(string),
		RiskLevel:   riskLevel,
		Conclusion:  getStringOrEmpty(item, "conclusion"),
		ReviewNote:  getStringOrEmpty(item, "review_note"),
	}

	return s.sceneRepo.Create(scene)
}

func (s *BatchImportService) importPropList(item map[string]interface{}, index int, result *schemas.BatchImportResult) error {
	code := item["code"].(string)

	existing, _ := s.propRepo.GetByCode(code)
	if existing != nil {
		result.Conflicts = append(result.Conflicts, schemas.BatchImportConflict{
			Index:      index,
			Type:       "duplicate",
			Field:      "code",
			Message:    fmt.Sprintf("Prop list with code %s already exists", code),
			Suggestion: "使用不同的编号或更新现有记录",
		})
		return fmt.Errorf("duplicate code: %s", code)
	}

	version, ok := item["version"].(int)
	if !ok {
		version = 1
	}

	prop := &models.PropList{
		Code:        code,
		Name:        item["name"].(string),
		Status:      item["status"].(string),
		Responsible: item["responsible"].(string),
		Conclusion:  getStringOrEmpty(item, "conclusion"),
		ReviewNote:  getStringOrEmpty(item, "review_note"),
		Version:     version,
	}

	return s.propRepo.Create(prop)
}

func (s *BatchImportService) importActorSchedule(item map[string]interface{}, index int, result *schemas.BatchImportResult) error {
	code := item["code"].(string)

	existing, _ := s.actorRepo.GetByCode(code)
	if existing != nil {
		result.Conflicts = append(result.Conflicts, schemas.BatchImportConflict{
			Index:      index,
			Type:       "duplicate",
			Field:      "code",
			Message:    fmt.Sprintf("Actor schedule with code %s already exists", code),
			Suggestion: "使用不同的编号或更新现有记录",
		})
		return fmt.Errorf("duplicate code: %s", code)
	}

	version, ok := item["version"].(int)
	if !ok {
		version = 1
	}

	amount, ok := item["amount"].(float64)
	if !ok {
		amount = 0
	}

	actor := &models.ActorSchedule{
		Code:        code,
		Name:        item["name"].(string),
		Status:      item["status"].(string),
		Responsible: item["responsible"].(string),
		ReviewNote:  getStringOrEmpty(item, "review_note"),
		Version:     version,
		Amount:      amount,
	}

	return s.actorRepo.Create(actor)
}

func (s *BatchImportService) importDeliveryClip(item map[string]interface{}, index int, result *schemas.BatchImportResult) error {
	code := item["code"].(string)

	existing, _ := s.deliveryRepo.GetByCode(code)
	if existing != nil {
		result.Conflicts = append(result.Conflicts, schemas.BatchImportConflict{
			Index:      index,
			Type:       "duplicate",
			Field:      "code",
			Message:    fmt.Sprintf("Delivery clip with code %s already exists", code),
			Suggestion: "使用不同的编号或更新现有记录",
		})
		return fmt.Errorf("duplicate code: %s", code)
	}

	version, ok := item["version"].(int)
	if !ok {
		version = 1
	}

	amount, ok := item["amount"].(float64)
	if !ok {
		amount = 0
	}

	clip := &models.DeliveryClip{
		Code:        code,
		Name:        item["name"].(string),
		Status:      item["status"].(string),
		Responsible: item["responsible"].(string),
		Version:     version,
		Amount:      amount,
		Evidence:    getStringOrEmpty(item, "evidence"),
	}

	return s.deliveryRepo.Create(clip)
}

func (s *BatchImportService) importReshootRequest(item map[string]interface{}, index int, result *schemas.BatchImportResult) error {
	code := item["code"].(string)

	existing, _ := s.reshootRepo.GetByCode(code)
	if existing != nil {
		result.Conflicts = append(result.Conflicts, schemas.BatchImportConflict{
			Index:      index,
			Type:       "duplicate",
			Field:      "code",
			Message:    fmt.Sprintf("Reshoot request with code %s already exists", code),
			Suggestion: "使用不同的编号或更新现有记录",
		})
		return fmt.Errorf("duplicate code: %s", code)
	}

	amount, ok := item["amount"].(float64)
	if !ok {
		amount = 0
	}

	reshoot := &models.ReshootRequest{
		Code:        code,
		Name:        item["name"].(string),
		Status:      item["status"].(string),
		Responsible: item["responsible"].(string),
		Amount:      amount,
		Evidence:    getStringOrEmpty(item, "evidence"),
	}

	return s.reshootRepo.Create(reshoot)
}

func (s *BatchImportService) importShortVideoRecord(item map[string]interface{}, index int, result *schemas.BatchImportResult) error {
	code := item["code"].(string)

	existing, _ := s.videoRepo.GetByCode(code)
	if existing != nil {
		result.Conflicts = append(result.Conflicts, schemas.BatchImportConflict{
			Index:      index,
			Type:       "duplicate",
			Field:      "code",
			Message:    fmt.Sprintf("Short video record with code %s already exists", code),
			Suggestion: "使用不同的编号或更新现有记录",
		})
		return fmt.Errorf("duplicate code: %s", code)
	}

	video := &models.ShortVideoRecord{
		Code:        code,
		Name:        item["name"].(string),
		Status:      item["status"].(string),
		Responsible: item["responsible"].(string),
		Evidence:    getStringOrEmpty(item, "evidence"),
	}

	return s.videoRepo.Create(video)
}

func (s *BatchImportService) isValidStatus(status string) bool {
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

func (s *BatchImportService) isValidRiskLevel(riskLevel string) bool {
	validLevels := []string{
		models.RiskLevelLow,
		models.RiskLevelMedium,
		models.RiskLevelHigh,
		models.RiskLevelCritical,
	}

	for _, valid := range validLevels {
		if riskLevel == valid {
			return true
		}
	}

	return false
}

func getStringOrEmpty(item map[string]interface{}, key string) string {
	val, ok := item[key"].(string)
	if !ok {
		return ""
	}
	return val
}