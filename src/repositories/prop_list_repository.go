package repositories

import (
	"database/sql"
	"fmt"
	"time"

	"shortvideo-script-api/src/models"
)

type PropListRepository struct {
	db *sql.DB
}

func NewPropListRepository(db *sql.DB) *PropListRepository {
	return &PropListRepository{db: db}
}

func (r *PropListRepository) Create(p *models.PropList) error {
	query := `INSERT INTO prop_lists (code, name, status, responsible, conclusion, review_note, version, created_at, updated_at) 
	          VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`
	now := time.Now()
	result, err := r.db.Exec(query, p.Code, p.Name, p.Status, p.Responsible, p.Conclusion, p.ReviewNote, p.Version, now, now)
	if err != nil {
		return err
	}
	p.ID, _ = result.LastInsertId()
	p.CreatedAt = now
	p.UpdatedAt = now
	return nil
}

func (r *PropListRepository) GetByID(id int64) (*models.PropList, error) {
	p := &models.PropList{}
	query := `SELECT id, code, name, status, responsible, conclusion, review_note, version, created_at, updated_at 
	          FROM prop_lists WHERE id = ?`
	err := r.db.QueryRow(query, id).Scan(&p.ID, &p.Code, &p.Name, &p.Status, &p.Responsible, &p.Conclusion, &p.ReviewNote, &p.Version, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return p, nil
}

func (r *PropListRepository) GetByCode(code string) (*models.PropList, error) {
	p := &models.PropList{}
	query := `SELECT id, code, name, status, responsible, conclusion, review_note, version, created_at, updated_at 
	          FROM prop_lists WHERE code = ?`
	err := r.db.QueryRow(query, code).Scan(&p.ID, &p.Code, &p.Name, &p.Status, &p.Responsible, &p.Conclusion, &p.ReviewNote, &p.Version, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return p, nil
}

func (r *PropListRepository) List(filter map[string]interface{}, page, limit int, sortBy, sortDir string) ([]models.PropList, int64, error) {
	baseQuery := `SELECT id, code, name, status, responsible, conclusion, review_note, version, created_at, updated_at FROM prop_lists`
	countQuery := `SELECT COUNT(*) FROM prop_lists`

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

	var items []models.PropList
	for rows.Next() {
		var p models.PropList
		err := rows.Scan(&p.ID, &p.Code, &p.Name, &p.Status, &p.Responsible, &p.Conclusion, &p.ReviewNote, &p.Version, &p.CreatedAt, &p.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, p)
	}

	return items, total, nil
}

func (r *PropListRepository) Update(id int64, p *models.PropList) error {
	query := `UPDATE prop_lists SET name = ?, status = ?, responsible = ?, conclusion = ?, review_note = ?, version = ?, updated_at = ? WHERE id = ?`
	now := time.Now()
	_, err := r.db.Exec(query, p.Name, p.Status, p.Responsible, p.Conclusion, p.ReviewNote, p.Version, now, id)
	if err != nil {
		return err
	}
	p.UpdatedAt = now
	return nil
}

func (r *PropListRepository) Delete(id int64) error {
	_, err := r.db.Exec("DELETE FROM prop_lists WHERE id = ?", id)
	return err
}

func (r *PropListRepository) CountByStatus(status string) (int64, error) {
	var count int64
	err := r.db.QueryRow("SELECT COUNT(*) FROM prop_lists WHERE status = ?", status).Scan(&count)
	return count, err
}

func (r *PropListRepository) CountTotal() (int64, error) {
	var count int64
	err := r.db.QueryRow("SELECT COUNT(*) FROM prop_lists").Scan(&count)
	return count, err
}

func (r *PropListRepository) CheckConflict(propCode string, sceneID int64) (bool, string, error) {
	return false, "", nil
}