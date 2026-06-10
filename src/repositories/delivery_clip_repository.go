package repositories

import (
	"database/sql"
	"fmt"
	"time"

	"shortvideo-script-api/src/models"
)

type DeliveryClipRepository struct {
	db *sql.DB
}

func NewDeliveryClipRepository(db *sql.DB) *DeliveryClipRepository {
	return &DeliveryClipRepository{db: db}
}

func (r *DeliveryClipRepository) Create(d *models.DeliveryClip) error {
	query := `INSERT INTO delivery_clips (code, name, status, responsible, version, amount, evidence, created_at, updated_at) 
	          VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`
	now := time.Now()
	result, err := r.db.Exec(query, d.Code, d.Name, d.Status, d.Responsible, d.Version, d.Amount, d.Evidence, now, now)
	if err != nil {
		return err
	}
	d.ID, _ = result.LastInsertId()
	d.CreatedAt = now
	d.UpdatedAt = now
	return nil
}

func (r *DeliveryClipRepository) GetByID(id int64) (*models.DeliveryClip, error) {
	d := &models.DeliveryClip{}
	query := `SELECT id, code, name, status, responsible, version, amount, evidence, created_at, updated_at 
	          FROM delivery_clips WHERE id = ?`
	err := r.db.QueryRow(query, id).Scan(&d.ID, &d.Code, &d.Name, &d.Status, &d.Responsible, &d.Version, &d.Amount, &d.Evidence, &d.CreatedAt, &d.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return d, nil
}

func (r *DeliveryClipRepository) List(filter map[string]interface{}, page, limit int, sortBy, sortDir string) ([]models.DeliveryClip, int64, error) {
	baseQuery := `SELECT id, code, name, status, responsible, version, amount, evidence, created_at, updated_at FROM delivery_clips`
	countQuery := `SELECT COUNT(*) FROM delivery_clips`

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

	var items []models.DeliveryClip
	for rows.Next() {
		var d models.DeliveryClip
		err := rows.Scan(&d.ID, &d.Code, &d.Name, &d.Status, &d.Responsible, &d.Version, &d.Amount, &d.Evidence, &d.CreatedAt, &d.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, d)
	}

	return items, total, nil
}

func (r *DeliveryClipRepository) Update(id int64, d *models.DeliveryClip) error {
	query := `UPDATE delivery_clips SET name = ?, status = ?, responsible = ?, version = ?, amount = ?, evidence = ?, updated_at = ? WHERE id = ?`
	now := time.Now()
	_, err := r.db.Exec(query, d.Name, d.Status, d.Responsible, d.Version, d.Amount, d.Evidence, now, id)
	if err != nil {
		return err
	}
	d.UpdatedAt = now
	return nil
}

func (r *DeliveryClipRepository) Delete(id int64) error {
	_, err := r.db.Exec("DELETE FROM delivery_clips WHERE id = ?", id)
	return err
}

func (r *DeliveryClipRepository) CountByStatus(status string) (int64, error) {
	var count int64
	err := r.db.QueryRow("SELECT COUNT(*) FROM delivery_clips WHERE status = ?", status).Scan(&count)
	return count, err
}

func (r *DeliveryClipRepository) CountTotal() (int64, error) {
	var count int64
	err := r.db.QueryRow("SELECT COUNT(*) FROM delivery_clips").Scan(&count)
	return count, err
}