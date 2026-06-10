package services

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"shortvideo-script-api/src/database"
	"shortvideo-script-api/src/models"
	"shortvideo-script-api/src/repositories"
	"shortvideo-script-api/src/schemas"
)

type ScriptParagraphService struct {
	repo          *repositories.ScriptParagraphRepository
	auditRepo     *repositories.AuditSnapshotRepository
	ruleRepo      *repositories.RuleConfigRepository
}

func NewScriptParagraphService() *ScriptParagraphService {
	return &ScriptParagraphService{
		repo:      repositories.NewScriptParagraphRepository(database.DB),
		auditRepo: repositories.NewAuditSnapshotRepository(database.DB),
		ruleRepo:  repositories.NewRuleConfigRepository(database.DB),
	}
}

func (s *ScriptParagraphService) Create(req *schemas.ScriptParagraphCreate) (*models.ScriptParagraph, error) {
	existing, _ := s.repo.GetByCode(req.Code)
	if existing != nil {
		return nil, errors.New("script paragraph with this code already exists")
	}

	p := &models.ScriptParagraph{
		Code:          req.Code,
		Name:          req.Name,
		Status:        req.Status,
		Responsible:   req.Responsible,
		Deadline:      req.Deadline,
		SourceChannel: req.SourceChannel,
		RiskLevel:     req.RiskLevel,
	}

	if err := s.repo.Create(p); err != nil {
		return nil, err
	}

	s.createAuditSnapshot(p, "create", "", req.Responsible, "Initial creation")

	return p, nil
}

func (s *ScriptParagraphService) GetByID(id int64) (*models.ScriptParagraph, error) {
	return s.repo.GetByID(id)
}

func (s *ScriptParagraphService) List(filter *schemas.ScriptParagraphFilter) (*schemas.PaginatedResponse, error) {
	page := filter.Page
	if page < 1 {
		page = 1
	}
	limit := filter.Limit
	if limit < 1 {
		limit = 20
	}

	filterMap := make(map[string]interface{})
	if filter.Status != "" {
		filterMap["status"] = filter.Status
	}
	if filter.Responsible != "" {
		filterMap["responsible"] = filter.Responsible
	}
	if filter.RiskLevel != "" {
		filterMap["risk_level"] = filter.RiskLevel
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

func (s *ScriptParagraphService) Update(id int64, req *schemas.ScriptParagraphUpdate) (*models.ScriptParagraph, error) {
	p, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	oldData, _ := json.Marshal(p)

	if req.Name != "" {
		p.Name = req.Name
	}
	if req.Status != "" {
		p.Status = req.Status
	}
	if req.Responsible != "" {
		p.Responsible = req.Responsible
	}
	if !req.Deadline.IsZero() {
		p.Deadline = req.Deadline
	}
	if req.SourceChannel != "" {
		p.SourceChannel = req.SourceChannel
	}
	if req.RiskLevel != "" {
		p.RiskLevel = req.RiskLevel
	}

	if err := s.repo.Update(id, p); err != nil {
		return nil, err
	}

	newData, _ := json.Marshal(p)
	s.createAuditSnapshot(p, "update", string(oldData), p.Responsible, string(newData))

	return p, nil
}

func (s *ScriptParagraphService) Delete(id int64) error {
	p, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}

	s.createAuditSnapshot(p, "delete", "", p.Responsible, "Deleted")

	return s.repo.Delete(id)
}

func (s *ScriptParagraphService) TransitionStatus(req *schemas.StatusTransitionRequest) (*schemas.StatusTransitionResponse, error) {
	p, err := s.repo.GetByID(req.EntityID)
	if err != nil {
		return nil, err
	}

	oldStatus := p.Status

	if !s.isValidTransition(p.Status, req.NewStatus) {
		return nil, fmt.Errorf("invalid status transition from %s to %s", p.Status, req.NewStatus)
	}

	oldData, _ := json.Marshal(p)
	p.Status = req.NewStatus

	if err := s.repo.Update(req.EntityID, p); err != nil {
		return nil, err
	}

	newData, _ := json.Marshal(p)
	snapshot := &models.AuditSnapshot{
		EntityType: "script_paragraph",
		EntityID:   req.EntityID,
		OldValue:   string(oldData),
		NewValue:   string(newData),
		Operation:  "status_transition",
		Reason:     req.Reason,
		Operator:   req.Operator,
	}
	s.auditRepo.Create(snapshot)

	return &schemas.StatusTransitionResponse{
		Success:   true,
		OldStatus: oldStatus,
		NewStatus: req.NewStatus,
		Message:   fmt.Sprintf("Status transitioned from %s to %s", oldStatus, req.NewStatus),
	}, nil
}

func (s *ScriptParagraphService) isValidTransition(oldStatus, newStatus string) bool {
	validTransitions := map[string][]string{
		models.StatusPending:    {models.StatusProcessing, models.StatusRejected},
		models.StatusProcessing: {models.StatusCompleted, models.StatusReviewing, models.StatusRejected},
		models.StatusReviewing:  {models.StatusCompleted, models.StatusProcessing, models.StatusRejected},
		models.StatusCompleted:  {models.StatusArchived},
		models.StatusRejected:   {models.StatusPending, models.StatusProcessing},
	}

	allowed, exists := validTransitions[oldStatus]
	if !exists {
		return false
	}

	for _, status := range allowed {
		if status == newStatus {
			return true
		}
	}

	return false
}

func (s *ScriptParagraphService) createAuditSnapshot(p *models.ScriptParagraph, operation, oldValue, operator, newValue string) {
	data, _ := json.Marshal(p)
	snapshot := &models.AuditSnapshot{
		EntityType: "script_paragraph",
		EntityID:   p.ID,
		OldValue:   oldValue,
		NewValue:   string(data),
		Operation:  operation,
		Operator:   operator,
	}
	s.auditRepo.Create(snapshot)
}