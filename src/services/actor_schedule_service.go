package services

import (
	"encoding/json"
	"errors"

	"shortvideo-script-api/src/database"
	"shortvideo-script-api/src/models"
	"shortvideo-script-api/src/repositories"
	"shortvideo-script-api/src/schemas"
)

type ActorScheduleService struct {
	repo      *repositories.ActorScheduleRepository
	auditRepo *repositories.AuditSnapshotRepository
}

func NewActorScheduleService() *ActorScheduleService {
	return &ActorScheduleService{
		repo:      repositories.NewActorScheduleRepository(database.DB),
		auditRepo: repositories.NewAuditSnapshotRepository(database.DB),
	}
}

func (s *ActorScheduleService) Create(req *schemas.ActorScheduleCreate) (*models.ActorSchedule, error) {
	existing, _ := s.repo.GetByCode(req.Code)
	if existing != nil {
		return nil, errors.New("actor schedule with this code already exists")
	}

	actor := &models.ActorSchedule{
		Code:        req.Code,
		Name:        req.Name,
		Status:      req.Status,
		Responsible: req.Responsible,
		ReviewNote:  req.ReviewNote,
		Version:     req.Version,
		Amount:      req.Amount,
	}

	if actor.Version == 0 {
		actor.Version = 1
	}

	if err := s.repo.Create(actor); err != nil {
		return nil, err
	}

	s.createAuditSnapshot(actor, "create", "", req.Responsible, "Initial creation")

	return actor, nil
}

func (s *ActorScheduleService) GetByID(id int64) (*models.ActorSchedule, error) {
	return s.repo.GetByID(id)
}

func (s *ActorScheduleService) List(filter *schemas.ActorScheduleFilter) (*schemas.PaginatedResponse, error) {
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

func (s *ActorScheduleService) Update(id int64, req *schemas.ActorScheduleUpdate) (*models.ActorSchedule, error) {
	actor, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	oldData, _ := json.Marshal(actor)

	if req.Name != "" {
		actor.Name = req.Name
	}
	if req.Status != "" {
		actor.Status = req.Status
	}
	if req.Responsible != "" {
		actor.Responsible = req.Responsible
	}
	if req.ReviewNote != "" {
		actor.ReviewNote = req.ReviewNote
	}
	if req.Version > 0 {
		actor.Version = req.Version
	}
	if req.Amount > 0 {
		actor.Amount = req.Amount
	}

	if err := s.repo.Update(id, actor); err != nil {
		return nil, err
	}

	newData, _ := json.Marshal(actor)
	s.createAuditSnapshot(actor, "update", string(oldData), actor.Responsible, string(newData))

	return actor, nil
}

func (s *ActorScheduleService) Delete(id int64) error {
	actor, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}

	s.createAuditSnapshot(actor, "delete", "", actor.Responsible, "Deleted")

	return s.repo.Delete(id)
}

func (s *ActorScheduleService) createAuditSnapshot(actor *models.ActorSchedule, operation, oldValue, operator, newValue string) {
	data, _ := json.Marshal(actor)
	snapshot := &models.AuditSnapshot{
		EntityType: "actor_schedule",
		EntityID:   actor.ID,
		OldValue:   oldValue,
		NewValue:   string(data),
		Operation:  operation,
		Operator:   operator,
	}
	s.auditRepo.Create(snapshot)
}