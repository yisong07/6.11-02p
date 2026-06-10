package services

import (
	"encoding/json"
	"fmt"

	"shortvideo-script-api/src/database"
	"shortvideo-script-api/src/models"
	"shortvideo-script-api/src/repositories"
	"shortvideo-script-api/src/schemas"
)

type AuditSnapshotService struct {
	repo *repositories.AuditSnapshotRepository
}

func NewAuditSnapshotService() *AuditSnapshotService {
	return &AuditSnapshotService{
		repo: repositories.NewAuditSnapshotRepository(database.DB),
	}
}

func (s *AuditSnapshotService) GetByID(id int64) (*models.AuditSnapshot, error) {
	return s.repo.GetByID(id)
}

func (s *AuditSnapshotService) List(filter *schemas.AuditSnapshotFilter) (*schemas.PaginatedResponse, error) {
	page := filter.Page
	if page < 1 {
		page = 1
	}
	limit := filter.Limit
	if limit < 1 {
		limit = 20
	}

	filterMap := make(map[string]interface{})
	if filter.EntityType != "" {
		filterMap["entity_type"] = filter.EntityType
	}
	if filter.EntityID > 0 {
		filterMap["entity_id"] = filter.EntityID
	}
	if filter.Operation != "" {
		filterMap["operation"] = filter.Operation
	}
	if filter.Operator != "" {
		filterMap["operator"] = filter.Operator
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

func (s *AuditSnapshotService) GetByEntity(entityType string, entityID int64) ([]models.AuditSnapshot, error) {
	return s.repo.GetByEntity(entityType, entityID)
}

func (s *AuditSnapshotService) CreateSnapshot(entityType string, entityID int64, oldValue, newValue, operation, reason, conclusion, operator, rollbackHint string) (*models.AuditSnapshot, error) {
	snapshot := &models.AuditSnapshot{
		EntityType:   entityType,
		EntityID:     entityID,
		OldValue:     oldValue,
		NewValue:     newValue,
		Operation:    operation,
		Reason:       reason,
		Conclusion:   conclusion,
		Operator:     operator,
		RollbackHint: rollbackHint,
	}

	if err := s.repo.Create(snapshot); err != nil {
		return nil, err
	}

	return snapshot, nil
}

func (s *AuditSnapshotService) GetRollbackHint(snapshotID int64) (string, error) {
	snapshot, err := s.repo.GetByID(snapshotID)
	if err != nil {
		return "", err
	}

	if snapshot.RollbackHint == "" {
		return "无回滚建议", nil
	}

	return snapshot.RollbackHint, nil
}

func (s *AuditSnapshotService) GetEntityHistory(entityType string, entityID int64) (string, error) {
	snapshots, err := s.repo.GetByEntity(entityType, entityID)
	if err != nil {
		return "", err
	}

	if len(snapshots) == 0 {
		return "无历史记录", nil
	}

	history := fmt.Sprintf("实体 %s (ID: %d) 的历史记录:\n", entityType, entityID)
	for i, snapshot := range snapshots {
		history += fmt.Sprintf("%d. 操作: %s, 时间: %s, 操作者: %s\n", i+1, snapshot.Operation, snapshot.CreatedAt.Format("2006-01-02 15:04:05"), snapshot.Operator)
		if snapshot.Reason != "" {
			history += fmt.Sprintf("   原因: %s\n", snapshot.Reason)
		}
		if snapshot.Conclusion != "" {
			history += fmt.Sprintf("   结论: %s\n", snapshot.Conclusion)
		}
	}

	return history, nil
}