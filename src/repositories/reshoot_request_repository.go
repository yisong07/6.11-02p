package repositories

import (
	"database/sql"
	"fmt"
	"time"

	"shortvideo-script-api/src/models"
)

type ReshootRequestRepository struct {
	db *sql.DB
}

func NewReshootRequestRepository(db *sql.DB) *ReshootRequestRepository {
	return &ReshootRequestRepository{db: db}
}

func (r *ReshootRequestRepository) Create(rr *models.ReshootRequest) error {
	query := `INSERT INTO reshoot_requests (code, name, status, responsible, amount, evidence, created_at, updated_at) 
	          VALUES (?, ?, ?, ?, ?, ?, ?, ?)`
	now := time.Now()
	result, err := r.db.Exec(query, rr.Code, rr.Name, rr.Status, rr.Responsible, rr.Amount, rr.Evidence, now, now)
	if err != nil {
		return err
	}
	rr.ID, _ = result.LastInsertId()
	rr.CreatedAt = now
	rr.UpdatedAt = now
	return nil
}

func (r *ReshootRequestRepository) GetByID(id int64) (*models.ReshootRequest, error) {
	rr := &models.ReshootRequest{}
	query := `SELECT id, code, name, status, responsible, amount, evidence, created_at, updated_at 
	          FROM reshoot_requests WHERE id = ?`
	err := r.db.QueryRow(query, id).Scan(&rr.ID, &rr.Code, &rr.Name, &rr.Status, &rr.Responsible, &rr.Amount, &rr.Evidence, &rr.CreatedAt, &rr.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return rr, nil
}

func (r *ReshootRequestRepository) List(filter map[string]interface{}, page, limit int, sortBy, sortDir string) ([]models.ReshootRequest, int64, error) {
	baseQuery := `SELECT id, code, name, status, responsible, amount, evidence, created_at, updated_at FROM reshoot_requests`
	countQuery := `SELECT COUNT(*) FROM reshoot_requests`

	whereClause := ""
	args := []interface{}{}

	if status, ok := filter["status"].(string); ok && status != "" {
		whereClause = " WHERE status = ?"
		args = append(args, status)
	}
	if responsible, ok := filter["responsible"].(string); ok && responsible != "" {
		if whereClause == "" {
			whereClause = " WHERE responsible = ?"
		} else {
			whereClause += " AND responsible = ?"
		}
		args = append(args, responsible)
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

	var items []models.ReshootRequest
	for rows.Next() {
		var rr models.ReshootRequest
		err := rows.Scan(&rr.ID, &rr.Code, &rr.Name, &rr.Status, &rr.Responsible, &rr.Amount, &rr.Evidence, &rr.CreatedAt, &rr.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, rr)
	}

	return items, total, nil
}

func (r *ReshootRequestRepository) Update(id int64, rr *models.ReshootRequest) error {
	query := `UPDATE reshoot_requests SET name = ?, status = ?, responsible = ?, amount = ?, evidence = ?, updated_at = ? WHERE id = ?`
	now := time.Now()
	_, err := r.db.Exec(query, rr.Name, rr.Status, rr.Responsible, rr.Amount, rr.Evidence, now, id)
	if err != nil {
		return err
	}
	rr.UpdatedAt = now
	return nil
}

func (r *ReshootRequestRepository) Delete(id int64) error {
	_, err := r.db.Exec("DELETE FROM reshoot_requests WHERE id = ?", id)
	return err
}

func (r *ReshootRequestRepository) CountByStatus(status string) (int64, error) {
	var count int64
	err := r.db.QueryRow("SELECT COUNT(*) FROM reshoot_requests WHERE status = ?", status).Scan(&count)
	return count, err
}

func (r *ReshootRequestRepository) CountTotal() (int64, error) {
	var count int64
	err := r.db.QueryRow("SELECT COUNT(*) FROM reshoot_requests").Scan(&count)
	return count, err
}