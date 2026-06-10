package services

import (
	"encoding/json"
	"errors"

	"shortvideo-script-api/src/database"
	"shortvideo-script-api/src/models"
	"shortvideo-script-api/src/repositories"
	"shortvideo-script-api/src/schemas"
)

type PropListService struct {
	repo      *repositories.PropListRepository
	auditRepo *repositories.AuditSnapshotRepository
}

func NewPropListService() *PropListService {
	return &PropListService{
		repo:      repositories.NewPropListRepository(database.DB),
		auditRepo: repositories.NewAuditSnapshotRepository(database.DB),
	}
}

func (s *PropListService) Create(req *schemas.PropListCreate) (*models.PropList, error) {
	existing, _ := s.repo.GetByCode(req.Code)
	if existing != nil {
		return nil, errors.New("prop list with this code already exists")
	}

	prop := &models.PropList{
		Code:        req.Code,
		Name:        req.Name,
		Status:      req.Status,
		Responsible: req.Responsible,
		Conclusion:  req.Conclusion,
		ReviewNote:  req.ReviewNote,
		Version:     req.Version,
	}

	if prop.Version == 0 {
		prop.Version = 1
	}

	if err := s.repo.Create(prop); err != nil {
		return nil, err
	}

	s.createAuditSnapshot(prop, "create", "", req.Responsible, "Initial creation")

	return prop, nil
}

func (s *PropListService) GetByID(id int64) (*models.PropList, error) {
	return s.repo.GetByID(id)
}

func (s *PropListService) List(filter *schemas.PropListFilter) (*schemas.PaginatedResponse, error) {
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

func (s *PropListService) Update(id int64, req *schemas.PropListUpdate) (*models.PropList, error) {
	prop, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	oldData, _ := json.Marshal(prop)

	if req.Name != "" {
		prop.Name = req.Name
	}
	if req.Status != "" {
		prop.Status = req.Status
	}
	if req.Responsible != "" {
		prop.Responsible = req.Responsible
	}
	if req.Conclusion != "" {
		prop.Conclusion = req.Conclusion
	}
	if req.ReviewNote != "" {
		prop.ReviewNote = req.ReviewNote
	}
	if req.Version > 0 {
		prop.Version = req.Version
	}

	if err := s.repo.Update(id, prop); err != nil {
		return nil, err
	}

	newData, _ := json.Marshal(prop)
	s.createAuditSnapshot(prop, "update", string(oldData), prop.Responsible, string(newData))

	return prop, nil
}

func (s *PropListService) Delete(id int64) error {
	prop, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}

	s.createAuditSnapshot(prop, "delete", "", prop.Responsible, "Deleted")

	return s.repo.Delete(id)
}

func (s *PropListService) createAuditSnapshot(prop *models.PropList, operation, oldValue, operator, newValue string) {
	data, _ := json.Marshal(prop)
	snapshot := &models.AuditSnapshot{
		EntityType: "prop_list",
		EntityID:   prop.ID,
		OldValue:   oldValue,
		NewValue:   string(data),
		Operation:  operation,
		Operator:   operator,
	}
	s.auditRepo.Create(snapshot)
}