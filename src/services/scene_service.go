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

type SceneService struct {
	repo      *repositories.SceneRepository
	auditRepo *repositories.AuditSnapshotRepository
}

func NewSceneService() *SceneService {
	return &SceneService{
		repo:      repositories.NewSceneRepository(database.DB),
		auditRepo: repositories.NewAuditSnapshotRepository(database.DB),
	}
}

func (s *SceneService) Create(req *schemas.SceneCreate) (*models.Scene, error) {
	existing, _ := s.repo.GetByCode(req.Code)
	if existing != nil {
		return nil, errors.New("scene with this code already exists")
	}

	scene := &models.Scene{
		Code:        req.Code,
		Name:        req.Name,
		Status:      req.Status,
		Responsible: req.Responsible,
		RiskLevel:   req.RiskLevel,
		Conclusion:  req.Conclusion,
		ReviewNote:  req.ReviewNote,
	}

	if err := s.repo.Create(scene); err != nil {
		return nil, err
	}

	s.createAuditSnapshot(scene, "create", "", req.Responsible, "Initial creation")

	return scene, nil
}

func (s *SceneService) GetByID(id int64) (*models.Scene, error) {
	return s.repo.GetByID(id)
}

func (s *SceneService) List(filter *schemas.SceneFilter) (*schemas.PaginatedResponse, error) {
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

func (s *SceneService) Update(id int64, req *schemas.SceneUpdate) (*models.Scene, error) {
	scene, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	oldData, _ := json.Marshal(scene)

	if req.Name != "" {
		scene.Name = req.Name
	}
	if req.Status != "" {
		scene.Status = req.Status
	}
	if req.Responsible != "" {
		scene.Responsible = req.Responsible
	}
	if req.RiskLevel != "" {
		scene.RiskLevel = req.RiskLevel
	}
	if req.Conclusion != "" {
		scene.Conclusion = req.Conclusion
	}
	if req.ReviewNote != "" {
		scene.ReviewNote = req.ReviewNote
	}

	if err := s.repo.Update(id, scene); err != nil {
		return nil, err
	}

	newData, _ := json.Marshal(scene)
	s.createAuditSnapshot(scene, "update", string(oldData), scene.Responsible, string(newData))

	return scene, nil
}

func (s *SceneService) Delete(id int64) error {
	scene, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}

	s.createAuditSnapshot(scene, "delete", "", scene.Responsible, "Deleted")

	return s.repo.Delete(id)
}

func (s *SceneService) createAuditSnapshot(scene *models.Scene, operation, oldValue, operator, newValue string) {
	data, _ := json.Marshal(scene)
	snapshot := &models.AuditSnapshot{
		EntityType: "scene",
		EntityID:   scene.ID,
		OldValue:   oldValue,
		NewValue:   string(data),
		Operation:  operation,
		Operator:   operator,
	}
	s.auditRepo.Create(snapshot)
}