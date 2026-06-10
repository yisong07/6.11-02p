package services

import (
	"fmt"
	"math"
	"time"

	"shortvideo-script-api/src/database"
	"shortvideo-script-api/src/models"
	"shortvideo-script-api/src/repositories"
	"shortvideo-script-api/src/schemas"
)

type StatisticsService struct {
	scriptRepo     *repositories.ScriptParagraphRepository
	storyboardRepo *repositories.StoryboardCardRepository
	sceneRepo      *repositories.SceneRepository
	propRepo       *repositories.PropListRepository
	deliveryRepo   *repositories.DeliveryClipRepository
	reshootRepo    *repositories.ReshootRequestRepository
	ruleRepo       *repositories.RuleConfigRepository
	auditRepo      *repositories.AuditSnapshotRepository
}

func NewStatisticsService() *StatisticsService {
	return &StatisticsService{
		scriptRepo:     repositories.NewScriptParagraphRepository(database.DB),
		storyboardRepo: repositories.NewStoryboardCardRepository(database.DB),
		sceneRepo:      repositories.NewSceneRepository(database.DB),
		propRepo:       repositories.NewPropListRepository(database.DB),
		deliveryRepo:   repositories.NewDeliveryClipRepository(database.DB),
		reshootRepo:    repositories.NewReshootRequestRepository(database.DB),
		ruleRepo:       repositories.NewRuleConfigRepository(database.DB),
		auditRepo:      repositories.NewAuditSnapshotRepository(database.DB),
	}
}

func (s *StatisticsService) CalculateCompletionRate(req *schemas.CompletionRateRequest) (*schemas.CompletionRateResponse, error) {
	scriptTotal, _ := s.scriptRepo.CountTotal()
	scriptCompleted, _ := s.scriptRepo.CountByStatus(models.StatusCompleted)
	scriptRate := calculateRate(scriptCompleted, scriptTotal)

	storyboardTotal, _ := s.storyboardRepo.CountTotal()
	storyboardCompleted, _ := s.storyboardRepo.CountByStatus(models.StatusCompleted)
	storyboardRate := calculateRate(storyboardCompleted, storyboardTotal)

	sceneTotal, _ := s.sceneRepo.CountTotal()
	sceneCompleted, _ := s.sceneRepo.CountByStatus(models.StatusCompleted)
	sceneRate := calculateRate(sceneCompleted, sceneTotal)

	propTotal, _ := s.propRepo.CountTotal()
	propCompleted, _ := s.propRepo.CountByStatus(models.StatusCompleted)
	propRate := calculateRate(propCompleted, propTotal)

	anomalySnapshots, _, _ := s.auditRepo.List(map[string]interface{}{"operation": "anomaly"}, 1, 1000, "id", "DESC")
	anomalyCount := len(anomalySnapshots)
	historicalAnomalyRate := calculateRate(int64(anomalyCount), scriptTotal+storyboardTotal+sceneTotal)

	weights := s.getWeights()

	scriptParagraphWeight := weights["script_paragraph"]
	storyboardCardWeight := weights["storyboard_card"]
	sceneWeight := weights["scene"]
	propListWeight := weights["prop_list"]
	anomalyWeight := weights["anomaly"]

	scriptParagraphContribution := scriptRate * scriptParagraphWeight
	storyboardCardContribution := storyboardRate * storyboardCardWeight
	sceneContribution := sceneRate * sceneWeight
	propListContribution := propRate * propListWeight
	anomalyContribution := (1 - historicalAnomalyRate) * anomalyWeight

	overallRate := scriptParagraphContribution + storyboardCardContribution + sceneContribution + propListContribution + anomalyContribution

	breakdown := []schemas.CompletionRateBreakdown{
		{
			Category:     "script_paragraph",
			Total:        scriptTotal,
			Completed:    scriptCompleted,
			Rate:         scriptRate,
			Weight:       scriptParagraphWeight,
			Contribution: scriptParagraphContribution,
			AnomalyCount: 0,
		},
		{
			Category:     "storyboard_card",
			Total:        storyboardTotal,
			Completed:    storyboardCompleted,
			Rate:         storyboardRate,
			Weight:       storyboardCardWeight,
			Contribution: storyboardCardContribution,
			AnomalyCount: 0,
		},
		{
			Category:     "scene",
			Total:        sceneTotal,
			Completed:    sceneCompleted,
			Rate:         sceneRate,
			Weight:       sceneWeight,
			Contribution: sceneContribution,
			AnomalyCount: 0,
		},
		{
			Category:     "prop_list",
			Total:        propTotal,
			Completed:    propCompleted,
			Rate:         propRate,
			Weight:       propListWeight,
			Contribution: propListContribution,
			AnomalyCount: 0,
		},
		{
			Category:     "historical_anomaly",
			Total:        scriptTotal + storyboardTotal + sceneTotal,
			Completed:    int64(anomalyCount),
			Rate:         historicalAnomalyRate,
			Weight:       anomalyWeight,
			Contribution: anomalyContribution,
			AnomalyCount: int64(anomalyCount),
		},
	}

	explanation := fmt.Sprintf(
		"分镜完成率 %.2f%% = 脚本段落 %.2f%% × %.2f + 分镜卡 %.2f%% × %.2f + 拍摄场次 %.2f%% × %.2f + 道具清单 %.2f%% × %.2f + 异常率 %.2f%% × %.2f",
		overallRate*100,
		scriptRate*100, scriptParagraphWeight,
		storyboardRate*100, storyboardCardWeight,
		sceneRate*100, sceneWeight,
		propRate*100, propListWeight,
		(1-historicalAnomalyRate)*100, anomalyWeight,
	)

	riskScore := s.calculateRiskScore(overallRate, historicalAnomalyRate)
	priority := s.calculatePriority(overallRate, riskScore)
	priorityColor := s.getPriorityColor(priority)
	slaCountdown := s.calculateSLACountdown(overallRate, priority)

	return &schemas.CompletionRateResponse{
		OverallRate:            overallRate,
		ScriptParagraphRate:     scriptRate,
		StoryboardCardRate:      storyboardRate,
		SceneRate:               sceneRate,
		PropListRate:            propRate,
		HistoricalAnomalyRate:   historicalAnomalyRate,
		Breakdown:               breakdown,
		Explanation:             explanation,
		RiskScore:               riskScore,
		Priority:                priority,
		PriorityColor:           priorityColor,
		SLACountdown:            slaCountdown,
	}, nil
}

func (s *StatisticsService) CalculatePriority(req *schemas.PriorityCalculationRequest) (*schemas.PriorityCalculationResponse, error) {
	completionRateReq := &schemas.CompletionRateRequest{}
	completionRateResp, err := s.CalculateCompletionRate(completionRateReq)
	if err != nil {
		return nil, err
	}

	reshootTotal, _ := s.reshootRepo.CountTotal()
	reshootCompleted, _ := s.reshootRepo.CountByStatus(models.StatusCompleted)
	reshootRate := calculateRate(reshootCompleted, reshootTotal)

	deliveryTotal, _ := s.deliveryRepo.CountTotal()
	deliveryCompleted, _ := s.deliveryRepo.CountByStatus(models.StatusCompleted)
	onTimeRate := calculateRate(deliveryCompleted, deliveryTotal)

	closeDuration := s.calculateCloseDuration(req.EntityType, req.EntityID)

	priority := s.calculatePriority(completionRateResp.OverallRate, completionRateResp.RiskScore)
	priorityColor := s.getPriorityColor(priority)
	slaCountdown := completionRateResp.SLACountdown

	explanation := fmt.Sprintf(
		"优先级 %d = 完成率 %.2f%% + 补拍率 %.2f%% + 准时率 %.2f%% + 关闭时长 %d天, 风险分 %.2f",
		priority,
		completionRateResp.OverallRate*100,
		reshootRate*100,
		onTimeRate*100,
		closeDuration,
		completionRateResp.RiskScore,
	)

	return &schemas.PriorityCalculationResponse{
		EntityID:       req.EntityID,
		EntityType:     req.EntityType,
		Priority:       priority,
		PriorityColor:  priorityColor,
		SLACountdown:   slaCountdown,
		CompletionRate: completionRateResp.OverallRate,
		ReshootRate:    reshootRate,
		OnTimeRate:     onTimeRate,
		CloseDuration:  closeDuration,
		Explanation:    explanation,
	}, nil
}

func (s *StatisticsService) getWeights() map[string]float64 {
	rules, err := s.ruleRepo.GetActiveRules()
	if err != nil || len(rules) == 0 {
		return map[string]float64{
			"script_paragraph": 0.25,
			"storyboard_card":  0.25,
			"scene":            0.20,
			"prop_list":        0.15,
			"anomaly":          0.15,
		}
	}

	weights := make(map[string]float64)
	for _, rule := range rules {
		weights[rule.RuleName] = rule.Weight
	}

	if len(weights) < 5 {
		weights["script_paragraph"] = 0.25
		weights["storyboard_card"] = 0.25
		weights["scene"] = 0.20
		weights["prop_list"] = 0.15
		weights["anomaly"] = 0.15
	}

	return weights
}

func (s *StatisticsService) calculateRiskScore(completionRate, anomalyRate float64) float64 {
	riskScore := (1 - completionRate) * 0.6 + anomalyRate * 0.4
	return math.Min(riskScore, 1.0)
}

func (s *StatisticsService) calculatePriority(completionRate, riskScore float64) int {
	if completionRate >= 0.9 && riskScore <= 0.1 {
		return 1
	} else if completionRate >= 0.7 && riskScore <= 0.3 {
		return 2
	} else if completionRate >= 0.5 && riskScore <= 0.5 {
		return 3
	} else if completionRate >= 0.3 && riskScore <= 0.7 {
		return 4
	} else {
		return 5
	}
}

func (s *StatisticsService) getPriorityColor(priority int) string {
	switch priority {
	case 1:
		return "green"
	case 2:
		return "blue"
	case 3:
		return "yellow"
	case 4:
		return "orange"
	case 5:
		return "red"
	default:
		return "gray"
	}
}

func (s *StatisticsService) calculateSLACountdown(completionRate float64, priority int) int {
	switch priority {
	case 1:
		return 30
	case 2:
		return 14
	case 3:
		return 7
	case 4:
		return 3
	case 5:
		return 1
	default:
		return 7
	}
}

func (s *StatisticsService) calculateCloseDuration(entityType string, entityID int64) int {
	snapshots, err := s.auditRepo.GetByEntity(entityType, entityID)
	if err != nil || len(snapshots) == 0 {
		return 0
	}

	var createTime, updateTime time.Time
	for _, snapshot := range snapshots {
		if snapshot.Operation == "create" {
			createTime = snapshot.CreatedAt
		}
		if snapshot.Operation == "update" || snapshot.Operation == "status_transition" {
			updateTime = snapshot.CreatedAt
		}
	}

	if createTime.IsZero() || updateTime.IsZero() {
		return 0
	}

	duration := updateTime.Sub(createTime)
	return int(duration.Hours() / 24)
}

func calculateRate(completed, total int64) float64 {
	if total == 0 {
		return 0
	}
	return float64(completed) / float64(total)
}