package repositories

import (
	"database/sql"
	"fmt"
	"time"

	"shortvideo-script-api/src/models"
)

type SceneRepository struct {
	db *sql.DB
}

func NewSceneRepository(db *sql.DB) *SceneRepository {
	return &SceneRepository{db: db}
}

func (r *SceneRepository) Create(s *models.Scene) error {
	query := `INSERT INTO scenes (code, name, status, responsible, risk_level, conclusion, review_note, created_at, updated_at) 
	          VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`
	now := time.Now()
	result, err := r.db.Exec(query, s.Code, s.Name, s.Status, s.Responsible, s.RiskLevel, s.Conclusion, s.ReviewNote, now, now)
	if err != nil {
		return err
	}
	s.ID, _ = result.LastInsertId()
	s.CreatedAt = now
	s.UpdatedAt = now
	return nil
}

func (r *SceneRepository) GetByID(id int64) (*models.Scene, error) {
	s := &models.Scene{}
	query := `SELECT id, code, name, status, responsible, risk_level, conclusion, review_note, created_at, updated_at 
	          FROM scenes WHERE id = ?`
	err := r.db.QueryRow(query, id).Scan(&s.ID, &s.Code, &s.Name, &s.Status, &s.Responsible, &s.RiskLevel, &s.Conclusion, &s.ReviewNote, &s.CreatedAt, &s.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return s, nil
}

func (r *SceneRepository) GetByCode(code string) (*models.Scene, error) {
	s := &models.Scene{}
	query := `SELECT id, code, name, status, responsible, risk_level, conclusion, review_note, created_at, updated_at 
	          FROM scenes WHERE code = ?`
	err := r.db.QueryRow(query, code).Scan(&s.ID, &s.Code, &s.Name, &s.Status, &s.Responsible, &s.RiskLevel, &s.Conclusion, &s.ReviewNote, &s.CreatedAt, &s.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return s, nil
}

func (r *SceneRepository) List(filter map[string]interface{}, page, limit int, sortBy, sortDir string) ([]models.Scene, int64, error) {
	baseQuery := `SELECT id, code, name, status, responsible, risk_level, conclusion, review_note, created_at, updated_at FROM scenes`
	countQuery := `SELECT COUNT(*) FROM scenes`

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

	var items []models.Scene
	for rows.Next() {
		var s models.Scene
		err := rows.Scan(&s.ID, &s.Code, &s.Name, &s.Status, &s.Responsible, &s.RiskLevel, &s.Conclusion, &s.ReviewNote, &s.CreatedAt, &s.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, s)
	}

	return items, total, nil
}

func (r *SceneRepository) Update(id int64, s *models.Scene) error {
	query := `UPDATE scenes SET name = ?, status = ?, responsible = ?, risk_level = ?, conclusion = ?, review_note = ?, updated_at = ? WHERE id = ?`
	now := time.Now()
	_, err := r.db.Exec(query, s.Name, s.Status, s.Responsible, s.RiskLevel, s.Conclusion, s.ReviewNote, now, id)
	if err != nil {
		return err
	}
	s.UpdatedAt = now
	return nil
}

func (r *SceneRepository) Delete(id int64) error {
	_, err := r.db.Exec("DELETE FROM scenes WHERE id = ?", id)
	return err
}

func (r *SceneRepository) CountByStatus(status string) (int64, error) {
	var count int64
	err := r.db.QueryRow("SELECT COUNT(*) FROM scenes WHERE status = ?", status).Scan(&count)
	return count, err
}

func (r *SceneRepository) CountTotal() (int64, error) {
	var count int64
	err := r.db.QueryRow("SELECT COUNT(*) FROM scenes").Scan(&count)
	return count, err
}

func (r *SceneRepository) CountByResponsibleAndStatus(responsible, status string) (int64, error) {
	var count int64
	err := r.db.QueryRow("SELECT COUNT(*) FROM scenes WHERE responsible = ? AND status = ?", responsible, status).Scan(&count)
	return count, err
}