package services

import (
	"encoding/json"
	"errors"

	"shortvideo-script-api/src/database"
	"shortvideo-script-api/src/models"
	"shortvideo-script-api/src/repositories"
	"shortvideo-script-api/src/schemas"
)

type DeliveryClipService struct {
	repo      *repositories.DeliveryClipRepository
	auditRepo *repositories.AuditSnapshotRepository
}

func NewDeliveryClipService() *DeliveryClipService {
	return &DeliveryClipService{
		repo:      repositories.NewDeliveryClipRepository(database.DB),
		auditRepo: repositories.NewAuditSnapshotRepository(database.DB),
	}
}

func (s *DeliveryClipService) Create(req *schemas.DeliveryClipCreate) (*models.DeliveryClip, error) {
	clip := &models.DeliveryClip{
		Code:        req.Code,
		Name:        req.Name,
		Status:      req.Status,
		Responsible: req.Responsible,
		Version:     req.Version,
		Amount:      req.Amount,
		Evidence:    req.Evidence,
	}

	if clip.Version == 0 {
		clip.Version = 1
	}

	if err := s.repo.Create(clip); err != nil {
		return nil, err
	}

	s.createAuditSnapshot(clip, "create", "", req.Responsible, "Initial creation")

	return clip, nil
}

func (s *DeliveryClipService) GetByID(id int64) (*models.DeliveryClip, error) {
	return s.repo.GetByID(id)
}

func (s *DeliveryClipService) List(filter *schemas.DeliveryClipFilter) (*schemas.PaginatedResponse, error) {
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

func (s *DeliveryClipService) Update(id int64, req *schemas.DeliveryClipUpdate) (*models.DeliveryClip, error) {
	clip, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	oldData, _ := json.Marshal(clip)

	if req.Name != "" {
		clip.Name = req.Name
	}
	if req.Status != "" {
		clip.Status = req.Status
	}
	if req.Responsible != "" {
		clip.Responsible = req.Responsible
	}
	if req.Version > 0 {
		clip.Version = req.Version
	}
	if req.Amount > 0 {
		clip.Amount = req.Amount
	}
	if req.Evidence != "" {
		clip.Evidence = req.Evidence
	}

	if err := s.repo.Update(id, clip); err != nil {
		return nil, err
	}

	newData, _ := json.Marshal(clip)
	s.createAuditSnapshot(clip, "update", string(oldData), clip.Responsible, string(newData))

	return clip, nil
}

func (s *DeliveryClipService) Delete(id int64) error {
	clip, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}

	s.createAuditSnapshot(clip, "delete", "", clip.Responsible, "Deleted")

	return s.repo.Delete(id)
}

func (s *DeliveryClipService) createAuditSnapshot(clip *models.DeliveryClip, operation, oldValue, operator, newValue string) {
	data, _ := json.Marshal(clip)
	snapshot := &models.AuditSnapshot{
		EntityType: "delivery_clip",
		EntityID:   clip.ID,
		OldValue:   oldValue,
		NewValue:   string(data),
		Operation:  operation,
		Operator:   operator,
	}
	s.auditRepo.Create(snapshot)
}

type ReshootRequestService struct {
	repo      *repositories.ReshootRequestRepository
	auditRepo *repositories.AuditSnapshotRepository
}

func NewReshootRequestService() *ReshootRequestService {
	return &ReshootRequestService{
		repo:      repositories.NewReshootRequestRepository(database.DB),
		auditRepo: repositories.NewAuditSnapshotRepository(database.DB),
	}
}

func (s *ReshootRequestService) Create(req *schemas.ReshootRequestCreate) (*models.ReshootRequest, error) {
	reshoot := &models.ReshootRequest{
		Code:        req.Code,
		Name:        req.Name,
		Status:      req.Status,
		Responsible: req.Responsible,
		Amount:      req.Amount,
		Evidence:    req.Evidence,
	}

	if err := s.repo.Create(reshoot); err != nil {
		return nil, err
	}

	s.createAuditSnapshot(reshoot, "create", "", req.Responsible, "Initial creation")

	return reshoot, nil
}

func (s *ReshootRequestService) GetByID(id int64) (*models.ReshootRequest, error) {
	return s.repo.GetByID(id)
}

func (s *ReshootRequestService) List(filter *schemas.ReshootRequestFilter) (*schemas.PaginatedResponse, error) {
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

func (s *ReshootRequestService) Update(id int64, req *schemas.ReshootRequestUpdate) (*models.ReshootRequest, error) {
	reshoot, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	oldData, _ := json.Marshal(reshoot)

	if req.Name != "" {
		reshoot.Name = req.Name
	}
	if req.Status != "" {
		reshoot.Status = req.Status
	}
	if req.Responsible != "" {
		reshoot.Responsible = req.Responsible
	}
	if req.Amount > 0 {
		reshoot.Amount = req.Amount
	}
	if req.Evidence != "" {
		reshoot.Evidence = req.Evidence
	}

	if err := s.repo.Update(id, reshoot); err != nil {
		return nil, err
	}

	newData, _ := json.Marshal(reshoot)
	s.createAuditSnapshot(reshoot, "update", string(oldData), reshoot.Responsible, string(newData))

	return reshoot, nil
}

func (s *ReshootRequestService) Delete(id int64) error {
	reshoot, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}

	s.createAuditSnapshot(reshoot, "delete", "", reshoot.Responsible, "Deleted")

	return s.repo.Delete(id)
}

func (s *ReshootRequestService) createAuditSnapshot(reshoot *models.ReshootRequest, operation, oldValue, operator, newValue string) {
	data, _ := json.Marshal(reshoot)
	snapshot := &models.AuditSnapshot{
		EntityType: "reshoot_request",
		EntityID:   reshoot.ID,
		OldValue:   oldValue,
		NewValue:   string(data),
		Operation:  operation,
		Operator:   operator,
	}
	s.auditRepo.Create(snapshot)
}

type ShortVideoRecordService struct {
	repo      *repositories.ShortVideoRecordRepository
	auditRepo *repositories.AuditSnapshotRepository
}

func NewShortVideoRecordService() *ShortVideoRecordService {
	return &ShortVideoRecordService{
		repo:      repositories.NewShortVideoRecordRepository(database.DB),
		auditRepo: repositories.NewAuditSnapshotRepository(database.DB),
	}
}

func (s *ShortVideoRecordService) Create(req *schemas.ShortVideoRecordCreate) (*models.ShortVideoRecord, error) {
	video := &models.ShortVideoRecord{
		Code:        req.Code,
		Name:        req.Name,
		Status:      req.Status,
		Responsible: req.Responsible,
		Evidence:    req.Evidence,
	}

	if err := s.repo.Create(video); err != nil {
		return nil, err
	}

	s.createAuditSnapshot(video, "create", "", req.Responsible, "Initial creation")

	return video, nil
}

func (s *ShortVideoRecordService) GetByID(id int64) (*models.ShortVideoRecord, error) {
	return s.repo.GetByID(id)
}

func (s *ShortVideoRecordService) List(filter *schemas.ShortVideoRecordFilter) (*schemas.PaginatedResponse, error) {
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

func (s *ShortVideoRecordService) Update(id int64, req *schemas.ShortVideoRecordUpdate) (*models.ShortVideoRecord, error) {
	video, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	oldData, _ := json.Marshal(video)

	if req.Name != "" {
		video.Name = req.Name
	}
	if req.Status != "" {
		video.Status = req.Status
	}
	if req.Responsible != "" {
		video.Responsible = req.Responsible
	}
	if req.Evidence != "" {
		video.Evidence = req.Evidence
	}

	if err := s.repo.Update(id, video); err != nil {
		return nil, err
	}

	newData, _ := json.Marshal(video)
	s.createAuditSnapshot(video, "update", string(oldData), video.Responsible, string(newData))

	return video, nil
}

func (s *ShortVideoRecordService) Delete(id int64) error {
	video, err := s.repo.GetByID(id)
	if err != nil {
		return err
	}

	s.createAuditSnapshot(video, "delete", "", video.Responsible, "Deleted")

	return s.repo.Delete(id)
}

func (s *ShortVideoRecordService) createAuditSnapshot(video *models.ShortVideoRecord, operation, oldValue, operator, newValue string) {
	data, _ := json.Marshal(video)
	snapshot := &models.AuditSnapshot{
		EntityType: "short_video_record",
		EntityID:   video.ID,
		OldValue:   oldValue,
		NewValue:   string(data),
		Operation:  operation,
		Operator:   operator,
	}
	s.auditRepo.Create(snapshot)
}