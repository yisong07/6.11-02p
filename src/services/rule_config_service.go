package services

import (
	"encoding/json"
	"errors"
	"time"

	"shortvideo-script-api/src/database"
	"shortvideo-script-api/src/models"
	"shortvideo-script-api/src/repositories"
	"shortvideo-script-api/src/schemas"
)

type RuleConfigService struct {
	repo      *repositories.RuleConfigRepository
	auditRepo *repositories.AuditSnapshotRepository
}

func NewRuleConfigService() *RuleConfigService {
	return &RuleConfigService{
		repo:      repositories.NewRuleConfigRepository(database.DB),
		auditRepo: repositories.NewAuditSnapshotRepository(database.DB),
	}
}

func (s *RuleConfigService) Create(req *schemas.RuleConfigCreate) (*models.RuleConfig, error) {
	rule := &models.RuleConfig{
		RuleName:  req.RuleName,
		RuleType:  req.RuleType,
		Weight:    req.Weight,
		Threshold: req.Threshold,
		Version:   req.Version,
		Active:    req.Active,
		StartTime: req.StartTime,
		EndTime:   req.EndTime,
	}

	if rule.Version == 0 {
		rule.Version = 1
	}
	if rule.Weight == 0 {
		rule.Weight = 1.0
	}

	if err := s.repo.Create(rule); err != nil {
		return nil, err
	}

	s.createAuditSnapshot(rule, "create", "", "system", "Initial creation")

	return rule, nil
}

func (s *RuleConfigService) GetByID(id int64) (*models.RuleConfig, error) {
	return s.repo.GetByID(id)
}

func (s *RuleConfigService) GetByName(ruleName string) (*models.RuleConfig, error) {
	return s.repo.GetByName(ruleName)
}

func (s *RuleConfigService) List(filter *schemas.RuleConfigFilter) (*schemas.PaginatedResponse, error) {
	page := filter.Page
	if page < 1 {
		page = 1
	}
	limit := filter.Limit
	if limit < 1 {
		limit = 20
	}

	filterMap := make(map[string]interface{})
	if filter.RuleName != "" {
		filterMap["rule_name"] = filter.RuleName
	}
	if filter.RuleType != "" {
		filterMap["rule_type"] = filter.RuleType
	}
	if filter.Active != nil {
		filterMap["active"] = *filter.Active
	}

	items, total, err := s.repo.List(filterMap, page, limit, filter.SortBy, filter.SortDir)
	if err != nil {
		return nil, err
	}

	totalPages := int(total) / limit
	if int(total)%limit != 0 {
		totalPages++
	}

	return &schemas.PaginatedResponse{
		Data:       items,
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: totalPages,
	}, nil
}

func (s *RuleConfigService) Update(id int64, req *schemas.RuleConfigUpdate) (*models.RuleConfig, error) {
	rule, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	oldData, _ := json.Marshal(rule)

	if req.RuleName != "" {
		rule.RuleName = req.RuleName
	}
	if req.RuleType != "" {
		rule.RuleType = req.RuleType
	}
	if req.Weight > 0 {
		rule.Weight = req.Weight
	}
	if req.Threshold > 0 {
		rule.Threshold = req.Threshold
	}
	if req.Version > 0 {
		rule.Version = req.Version
	}
	rule.Active = req.Active
	if !req.StartTime.IsZero() {
		rule.StartTime = req.StartTime
	}
	if !req.EndTime.IsZero() {
		rule.EndTime = req.EndTime
	}

	if err := s.repo.Update(id, rule); err != nil {
		return nil, err
	}

	newData, _ := json.Marshal(rule)
	s.createAuditSnapshot(rule, "update", string(oldData), "system", string(newData))

	return rule, nil
}

func (s *RuleConfigService) Delete(id int64) error {
	rule, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}

	s.createAuditSnapshot(rule, "delete", "", "system", "Deleted")

	return s.repo.Delete(id)
}

func (s *RuleConfigService) GetActiveRules() ([]models.RuleConfig, error) {
	return s.repo.GetActiveRules()
}

func (s *RuleConfigService) createAuditSnapshot(rule *models.RuleConfig, operation, oldValue, operator, newValue string) {
	data, _ := json.Marshal(rule)
	snapshot := &models.AuditSnapshot{
		EntityType: "rule_config",
		EntityID:   rule.ID,
		OldValue:   oldValue,
		NewValue:   string(data),
		Operation:  operation,
		Operator:   operator,
	}
	s.auditRepo.Create(snapshot)
}