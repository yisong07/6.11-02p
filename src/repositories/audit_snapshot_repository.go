package repositories

import (
	"database/sql"
	"fmt"
	"time"

	"shortvideo-script-api/src/models"
)

type AuditSnapshotRepository struct {
	db *sql.DB
}

func NewAuditSnapshotRepository(db *sql.DB) *AuditSnapshotRepository {
	return &AuditSnapshotRepository{db: db}
}

func (r *AuditSnapshotRepository) Create(a *models.AuditSnapshot) error {
	query := `INSERT INTO audit_snapshots (entity_type, entity_id, old_value, new_value, operation, reason, conclusion, operator, rollback_hint, created_at) 
	          VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	now := time.Now()
	result, err := r.db.Exec(query, a.EntityType, a.EntityID, a.OldValue, a.NewValue, a.Operation, a.Reason, a.Conclusion, a.Operator, a.RollbackHint, now)
	if err != nil {
		return err
	}
	a.ID, _ = result.LastInsertId()
	a.CreatedAt = now
	return nil
}

func (r *AuditSnapshotRepository) GetByID(id int64) (*models.AuditSnapshot, error) {
	a := &models.AuditSnapshot{}
	query := `SELECT id, entity_type, entity_id, old_value, new_value, operation, reason, conclusion, operator, rollback_hint, created_at 
	          FROM audit_snapshots WHERE id = ?`
	err := r.db.QueryRow(query, id).Scan(&a.ID, &a.EntityType, &a.EntityID, &a.OldValue, &a.NewValue, &a.Operation, &a.Reason, &a.Conclusion, &a.Operator, &a.RollbackHint, &a.CreatedAt)
	if err != nil {
		return nil, err
	}
	return a, nil
}

func (r *AuditSnapshotRepository) List(filter map[string]interface{}, page, limit int, sortBy, sortDir string) ([]models.AuditSnapshot, int64, error) {
	baseQuery := `SELECT id, entity_type, entity_id, old_value, new_value, operation, reason, conclusion, operator, rollback_hint, created_at FROM audit_snapshots`
	countQuery := `SELECT COUNT(*) FROM audit_snapshots`

	whereClause := ""
	args := []interface{}{}

	if entityType, ok := filter["entity_type"].(string); ok && entityType != "" {
		whereClause = " WHERE entity_type = ?"
		args = append(args, entityType)
	}
	if entityID, ok := filter["entity_id"].(int64); ok && entityID > 0 {
		if whereClause == "" {
			whereClause = " WHERE entity_id = ?"
		} else {
			whereClause += " AND entity_id = ?"
		}
		args = append(args, entityID)
	}
	if operation, ok := filter["operation"].(string); ok && operation != "" {
		if whereClause == "" {
			whereClause = " WHERE operation = ?"
		} else {
			whereClause += " AND operation = ?"
		}
		args = append(args, operation)
	}
	if operator, ok := filter["operator"].(string); ok && operator != "" {
		if whereClause == "" {
			whereClause = " WHERE operator = ?"
		} else {
			whereClause += " AND operator = ?"
		}
		args = append(args, operator)
	}

	var total int64
	err := r.db.QueryRow(countQuery+whereClause, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	if sortBy == "" {
		sortBy = "id"
	}
	if sortDir == "" {
		sortDir = "DESC"
	}

	offset := (page - 1) * limit
	query := fmt.Sprintf("%s%s ORDER BY %s %s LIMIT ? OFFSET ?", baseQuery, whereClause, sortBy, sortDir)
	args = append(args, limit, offset)

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var items []models.AuditSnapshot
	for rows.Next() {
		var a models.AuditSnapshot
		err := rows.Scan(&a.ID, &a.EntityType, &a.EntityID, &a.OldValue, &a.NewValue, &a.Operation, &a.Reason, &a.Conclusion, &a.Operator, &a.RollbackHint, &a.CreatedAt)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, a)
	}

	return items, total, nil
}

func (r *AuditSnapshotRepository) GetByEntity(entityType string, entityID int64) ([]models.AuditSnapshot, error) {
	query := `SELECT id, entity_type, entity_id, old_value, new_value, operation, reason, conclusion, operator, rollback_hint, created_at 
	          FROM audit_snapshots WHERE entity_type = ? AND entity_id = ? ORDER BY created_at DESC`
	rows, err := r.db.Query(query, entityType, entityID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []models.AuditSnapshot
	for rows.Next() {
		var a models.AuditSnapshot
		err := rows.Scan(&a.ID, &a.EntityType, &a.EntityID, &a.OldValue, &a.NewValue, &a.Operation, &a.Reason, &a.Conclusion, &a.Operator, &a.RollbackHint, &a.CreatedAt)
		if err != nil {
			return nil, err
		}
		items = append(items, a)
	}

	return items, nil
}