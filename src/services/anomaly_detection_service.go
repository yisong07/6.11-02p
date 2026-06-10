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

type AnomalyDetectionService struct {
	propRepo      *repositories.PropListRepository
	actorRepo     *repositories.ActorScheduleRepository
	sceneRepo     *repositories.SceneRepository
	auditRepo     *repositories.AuditSnapshotRepository
	ruleRepo      *repositories.RuleConfigRepository
}

func NewAnomalyDetectionService() *AnomalyDetectionService {
	return &AnomalyDetectionService{
		propRepo:  repositories.NewPropListRepository(database.DB),
		actorRepo: repositories.NewActorScheduleRepository(database.DB),
		sceneRepo: repositories.NewSceneRepository(database.DB),
		auditRepo: repositories.NewAuditSnapshotRepository(database.DB),
		ruleRepo:  repositories.NewRuleConfigRepository(database.DB),
	}
}

func (s *AnomalyDetectionService) DetectAnomaly(req *schemas.AnomalyDetectionRequest) (*schemas.AnomalyDetectionResponse, error) {
	switch req.EntityType {
	case "prop_list":
		return s.detectPropAnomaly(req)
	case "actor_schedule":
		return s.detectActorScheduleAnomaly(req)
	case "scene":
		return s.detectSceneAnomaly(req)
	default:
		return nil, fmt.Errorf("unsupported entity type: %s", req.EntityType)
	}
}

func (s *AnomalyDetectionService) detectPropAnomaly(req *schemas.AnomalyDetectionRequest) (*schemas.AnomalyDetectionResponse, error) {
	if req.EntityID > 0 {
		prop, err := s.propRepo.GetByID(req.EntityID)
		if err != nil {
			return nil, err
		}

		anomalyType := ""
		severity := ""
		hasAnomaly := false

		if prop.Status == models.StatusPending && prop.Conclusion == "" {
			anomalyType = "missing_conclusion"
			severity = models.RiskLevelMedium
			hasAnomaly = true
		}

		if prop.Version < 1 {
			anomalyType = "invalid_version"
			severity = models.RiskLevelHigh
			hasAnomaly = true
		}

		return &schemas.AnomalyDetectionResponse{
			HasAnomaly:        hasAnomaly,
			AnomalyType:       anomalyType,
			Severity:          severity,
			ResponsibleObject: prop.Responsible,
			ImpactScope:       []string{"scene", "storyboard_card"},
			SuggestedAction:   "补充道具清单处理结论并更新版本号",
			Deadline:          "24小时内",
			Explanation:       fmt.Sprintf("道具清单 %s 存在异常: %s", prop.Code, anomalyType),
			RelatedEntities:   []schemas.RelatedEntity{},
		}, nil
	}

	props, _, err := s.propRepo.List(map[string]interface{}{"status": models.StatusPending}, 1, 100, "id", "DESC")
	if err != nil {
		return nil, err
	}

	anomalyCount := 0
	for _, prop := range props {
		if prop.Conclusion == "" || prop.Version < 1 {
			anomalyCount++
		}
	}

	hasAnomaly := anomalyCount > 0
	threshold := req.Threshold
	if threshold == 0 {
		threshold = 0.3
	}

	anomalyRate := float64(anomalyCount) / float64(len(props))
	if anomalyRate > threshold {
		return &schemas.AnomalyDetectionResponse{
			HasAnomaly:        true,
			AnomalyType:       "batch_prop_anomaly",
			Severity:          models.RiskLevelHigh,
			ResponsibleObject: "道具统筹负责人",
			ImpactScope:       []string{"scene", "storyboard_card", "script_paragraph"},
			SuggestedAction:   "批量检查道具清单状态和结论，及时补充缺失信息",
			Deadline:          "48小时内",
			Explanation:       fmt.Sprintf("道具清单异常率 %.2f%% 超过阈值 %.2f%%，共 %d 个道具存在异常", anomalyRate*100, threshold*100, anomalyCount),
			RelatedEntities:   []schemas.RelatedEntity{},
		}, nil
	}

	return &schemas.AnomalyDetectionResponse{
		HasAnomaly:        false,
		AnomalyType:       "",
		Severity:          models.RiskLevelLow,
		ResponsibleObject: "",
		ImpactScope:       []string{},
		SuggestedAction:   "继续监控道具清单状态",
		Deadline:          "",
		Explanation:       "道具清单状态正常，无异常检测",
		RelatedEntities:   []schemas.RelatedEntity{},
	}, nil
}

func (s *AnomalyDetectionService) detectActorScheduleAnomaly(req *schemas.AnomalyDetectionRequest) (*schemas.AnomalyDetectionResponse, error) {
	if req.EntityID > 0 {
		actor, err := s.actorRepo.GetByID(req.EntityID)
		if err != nil {
			return nil, err
		}

		anomalyType := ""
		severity := ""
		hasAnomaly := false

		if actor.Status == models.StatusPending && actor.ReviewNote == "" {
			anomalyType = "missing_review_note"
			severity = models.RiskLevelMedium
			hasAnomaly = true
		}

		if actor.Amount <= 0 {
			anomalyType = "invalid_amount"
			severity = models.RiskLevelHigh
			hasAnomaly = true
		}

		return &schemas.AnomalyDetectionResponse{
			HasAnomaly:        hasAnomaly,
			AnomalyType:       anomalyType,
			Severity:          severity,
			ResponsibleObject: actor.Responsible,
			ImpactScope:       []string{"scene", "reshoot_request"},
			SuggestedAction:   "补充演员档期复核意见并确认金额",
			Deadline:          "24小时内",
			Explanation:       fmt.Sprintf("演员档期 %s 存在异常: %s", actor.Code, anomalyType),
			RelatedEntities:   []schemas.RelatedEntity{},
		}, nil
	}

	actors, _, err := s.actorRepo.List(map[string]interface{}{"status": models.StatusPending}, 1, 100, "id", "DESC")
	if err != nil {
		return nil, err
	}

	conflictCount := 0
	for _, actor := range actors {
		if actor.ReviewNote == "" || actor.Amount <= 0 {
			conflictCount++
		}
	}

	hasAnomaly := conflictCount > 0
	threshold := req.Threshold
	if threshold == 0 {
		threshold = 0.2
	}

	conflictRate := float64(conflictCount) / float64(len(actors))
	if conflictRate > threshold {
		return &schemas.AnomalyDetectionResponse{
			HasAnomaly:        true,
			AnomalyType:       "actor_schedule_conflict",
			Severity:          models.RiskLevelCritical,
			ResponsibleObject: "演员统筹负责人",
			ImpactScope:       []string{"scene", "reshoot_request", "delivery_clip"},
			SuggestedAction:   "立即协调演员档期冲突，更新复核意见和金额信息",
			Deadline:          "12小时内",
			Explanation:       fmt.Sprintf("演员档期冲突率 %.2f%% 超过阈值 %.2f%%，共 %d 个档期存在冲突", conflictRate*100, threshold*100, conflictCount),
			RelatedEntities:   []schemas.RelatedEntity{},
		}, nil
	}

	return &schemas.AnomalyDetectionResponse{
		HasAnomaly:        false,
		AnomalyType:       "",
		Severity:          models.RiskLevelLow,
		ResponsibleObject: "",
		ImpactScope:       []string{},
		SuggestedAction:   "继续监控演员档期状态",
		Deadline:          "",
		Explanation:       "演员档期状态正常，无冲突检测",
		RelatedEntities:   []schemas.RelatedEntity{},
	}, nil
}

func (s *AnomalyDetectionService) detectSceneAnomaly(req *schemas.AnomalyDetectionRequest) (*schemas.AnomalyDetectionResponse, error) {
	if req.EntityID > 0 {
		scene, err := s.sceneRepo.GetByID(req.EntityID)
		if err != nil {
			return nil, err
		}

		anomalyType := ""
		severity := ""
		hasAnomaly := false

		if scene.Status == models.StatusProcessing && scene.Conclusion == "" {
			anomalyType = "missing_conclusion"
			severity = models.RiskLevelMedium
			hasAnomaly = true
		}

		if scene.RiskLevel == models.RiskLevelCritical && scene.ReviewNote == "" {
			anomalyType = "critical_without_review"
			severity = models.RiskLevelCritical
			hasAnomaly = true
		}

		return &schemas.AnomalyDetectionResponse{
			HasAnomaly:        hasAnomaly,
			AnomalyType:       anomalyType,
			Severity:          severity,
			ResponsibleObject: scene.Responsible,
			ImpactScope:       []string{"storyboard_card", "delivery_clip"},
			SuggestedAction:   "补充拍摄场次处理结论和复核意见",
			Deadline:          "24小时内",
			Explanation:       fmt.Sprintf("拍摄场次 %s 存在异常: %s", scene.Code, anomalyType),
			RelatedEntities:   []schemas.RelatedEntity{},
		}, nil
	}

	return &schemas.AnomalyDetectionResponse{
		HasAnomaly:        false,
		AnomalyType:       "",
		Severity:          models.RiskLevelLow,
		ResponsibleObject: "",
		ImpactScope:       []string{},
		SuggestedAction:   "继续监控拍摄场次状态",
		Deadline:          "",
		Explanation:       "拍摄场次状态正常",
		RelatedEntities:   []schemas.RelatedEntity{},
	}, nil
}

func (s *AnomalyDetectionService) CheckArchiveBlocking(entityType string, entityID int64) (bool, string, error) {
	req := &schemas.AnomalyDetectionRequest{
		EntityType: entityType,
		EntityID:   entityID,
		Threshold:  0.1,
	}

	resp, err := s.DetectAnomaly(req)
	if err != nil {
		return false, "", err
	}

	if resp.HasAnomaly {
		blockingMessage := fmt.Sprintf("无法归档: %s 存在异常 %s，责任对象: %s，建议动作: %s，处理时限: %s",
			entityType, resp.AnomalyType, resp.ResponsibleObject, resp.SuggestedAction, resp.Deadline)
		return true, blockingMessage, nil
	}

	return false, "", nil
}