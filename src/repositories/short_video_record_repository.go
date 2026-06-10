package repositories

import (
	"database/sql"
	"fmt"
	"time"

	"shortvideo-script-api/src/models"
)

type ShortVideoRecordRepository struct {
	db *sql.DB
}

func NewShortVideoRecordRepository(db *sql.DB) *ShortVideoRecordRepository {
	return &ShortVideoRecordRepository{db: db}
}

func (r *ShortVideoRecordRepository) Create(s *models.ShortVideoRecord) error {
	query := `INSERT INTO short_video_records (code, name, status, responsible, evidence, created_at, updated_at) 
	          VALUES (?, ?, ?, ?, ?, ?, ?)`
	now := time.Now()
	result, err := r.db.Exec(query, s.Code, s.Name, s.Status, s.Responsible, s.Evidence, now, now)
	if err != nil {
		return err
	}
	s.ID, _ = result.LastInsertId()
	s.CreatedAt = now
	s.UpdatedAt = now
	return nil
}

func (r *ShortVideoRecordRepository) GetByID(id int64) (*models.ShortVideoRecord, error) {
	s := &models.ShortVideoRecord{}
	query := `SELECT id, code, name, status, responsible, evidence, created_at, updated_at 
	          FROM short_video_records WHERE id = ?`
	err := r.db.QueryRow(query, id).Scan(&s.ID, &s.Code, &s.Name, &s.Status, &s.Responsible, &s.Evidence, &s.CreatedAt, &s.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return s, nil
}

func (r *ShortVideoRecordRepository) List(filter map[string]interface{}, page, limit int, sortBy, sortDir string) ([]models.ShortVideoRecord, int64, error) {
	baseQuery := `SELECT id, code, name, status, responsible, evidence, created_at, updated_at FROM short_video_records`
	countQuery := `SELECT COUNT(*) FROM short_video_records`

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

	var items []models.ShortVideoRecord
	for rows.Next() {
		var s models.ShortVideoRecord
		err := rows.Scan(&s.ID, &s.Code, &s.Name, &s.Status, &s.Responsible, &s.Evidence, &s.CreatedAt, &s.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, s)
	}

	return items, total, nil
}

func (r *ShortVideoRecordRepository) Update(id int64, s *models.ShortVideoRecord) error {
	query := `UPDATE short_video_records SET name = ?, status = ?, responsible = ?, evidence = ?, updated_at = ? WHERE id = ?`
	now := time.Now()
	_, err := r.db.Exec(query, s.Name, s.Status, s.Responsible, s.Evidence, now, id)
	if err != nil {
		return err
	}
	s.UpdatedAt = now
	return nil
}

func (r *ShortVideoRecordRepository) Delete(id int64) error {
	_, err := r.db.Exec("DELETE FROM short_video_records WHERE id = ?", id)
	return err
}

func (r *ShortVideoRecordRepository) CountByStatus(status string) (int64, error) {
	var count int64
	err := r.db.QueryRow("SELECT COUNT(*) FROM short_video_records WHERE status = ?", status).Scan(&count)
	return count, err
}

func (r *ShortVideoRecordRepository) CountTotal() (int64, error) {
	var count int64
	err := r.db.QueryRow("SELECT COUNT(*) FROM short_video_records").Scan(&count)
	return count, err
}