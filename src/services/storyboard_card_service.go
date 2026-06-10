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

type StoryboardCardService struct {
	repo          *repositories.StoryboardCardRepository
	auditRepo     *repositories.AuditSnapshotRepository
	scriptRepo    *repositories.ScriptParagraphRepository
	ruleRepo      *repositories.RuleConfigRepository
}

func NewStoryboardCardService() *StoryboardCardService {
	return &StoryboardCardService{
		repo:       repositories.NewStoryboardCardRepository(database.DB),
		auditRepo:  repositories.NewAuditSnapshotRepository(database.DB),
		scriptRepo: repositories.NewScriptParagraphRepository(database.DB),
		ruleRepo:   repositories.NewRuleConfigRepository(database.DB),
	}
}

func (s *StoryboardCardService) Create(req *schemas.StoryboardCardCreate) (*models.StoryboardCard, error) {
	existing, _ := s.repo.GetByCode(req.Code)
	if existing != nil {
		return nil, errors.New("storyboard card with this code already exists")
	}

	card := &models.StoryboardCard{
		Code:          req.Code,
		Name:          req.Name,
		Status:        req.Status,
		Responsible:   req.Responsible,
		SourceChannel: req.SourceChannel,
		RiskLevel:     req.RiskLevel,
		Conclusion:    req.Conclusion,
	}

	if err := s.repo.Create(card); err != nil {
		return nil, err
	}

	s.createAuditSnapshot(card, "create", "", req.Responsible, "Initial creation")

	return card, nil
}

func (s *StoryboardCardService) GetByID(id int64) (*models.StoryboardCard, error) {
	return s.repo.GetByID(id)
}

func (s *StoryboardCardService) List(filter *schemas.StoryboardCardFilter) (*schemas.PaginatedResponse, error) {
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

func (s *StoryboardCardService) Update(id int64, req *schemas.StoryboardCardUpdate) (*models.StoryboardCard, error) {
	card, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	oldData, _ := json.Marshal(card)

	if req.Name != "" {
		card.Name = req.Name
	}
	if req.Status != "" {
		card.Status = req.Status
	}
	if req.Responsible != "" {
		card.Responsible = req.Responsible
	}
	if req.SourceChannel != "" {
		card.SourceChannel = req.SourceChannel
	}
	if req.RiskLevel != "" {
		card.RiskLevel = req.RiskLevel
	}
	if req.Conclusion != "" {
		card.Conclusion = req.Conclusion
	}

	if err := s.repo.Update(id, card); err != nil {
		return nil, err
	}

	newData, _ := json.Marshal(card)
	s.createAuditSnapshot(card, "update", string(oldData), card.Responsible, string(newData))

	return card, nil
}

func (s *StoryboardCardService) Delete(id int64) error {
	card, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}

	s.createAuditSnapshot(card, "delete", "", card.Responsible, "Deleted")

	return s.repo.Delete(id)
}

func (s *StoryboardCardService) SplitFromScriptParagraph(req *schemas.SplitStoryboardRequest) (*schemas.SplitStoryboardResponse, error) {
	script, err := s.scriptRepo.GetByID(req.ScriptParagraphID)
	if err != nil {
		return nil, fmt.Errorf("script paragraph not found: %w", err)
	}

	oldData, _ := json.Marshal(script)

	card := &models.StoryboardCard{
		Code:          fmt.Sprintf("SBC-%s-%d", script.Code, time.Now().Unix()),
		Name:          fmt.Sprintf("分镜卡 - %s", script.Name),
		Status:        models.StatusPending,
		Responsible:   script.Responsible,
		SourceChannel: script.SourceChannel,
		RiskLevel:     script.RiskLevel,
		Conclusion:    "",
	}

	if err := s.repo.Create(card); err != nil {
		return nil, fmt.Errorf("failed to create storyboard card: %w", err)
	}

	snapshot := &models.AuditSnapshot{
		EntityType:   "script_paragraph",
		EntityID:     script.ID,
		OldValue:     string(oldData),
		NewValue:     string(oldData),
		Operation:    "split_storyboard",
		Reason:       req.Reason,
		Operator:     req.Operator,
		Conclusion:   fmt.Sprintf("Created storyboard card %s", card.Code),
		RollbackHint: fmt.Sprintf("Delete storyboard card with id %d to rollback", card.ID),
	}
	s.auditRepo.Create(snapshot)

	return &schemas.SplitStoryboardResponse{
		Success: true,
		CreatedCards: []schemas.StoryboardCardResult{
			{ID: card.ID, Code: card.Code, Name: card.Name},
		},
		SnapshotID:  snapshot.ID,
		Explanation: fmt.Sprintf("Successfully split storyboard card from script paragraph %s", script.Code),
	}, nil
}

func (s *StoryboardCardService) createAuditSnapshot(card *models.StoryboardCard, operation, oldValue, operator, newValue string) {
	data, _ := json.Marshal(card)
	snapshot := &models.AuditSnapshot{
		EntityType: "storyboard_card",
		EntityID:   card.ID,
		OldValue:   oldValue,
		NewValue:   string(data),
		Operation:  operation,
		Operator:   operator,
	}
	s.auditRepo.Create(snapshot)
}