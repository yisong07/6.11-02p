package repositories

import (
	"database/sql"
	"fmt"
	"time"

	"shortvideo-script-api/src/models"
)

type ActorScheduleRepository struct {
	db *sql.DB
}

func NewActorScheduleRepository(db *sql.DB) *ActorScheduleRepository {
	return &ActorScheduleRepository{db: db}
}

func (r *ActorScheduleRepository) Create(a *models.ActorSchedule) error {
	query := `INSERT INTO actor_schedules (code, name, status, responsible, review_note, version, amount, created_at, updated_at) 
	          VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`
	now := time.Now()
	result, err := r.db.Exec(query, a.Code, a.Name, a.Status, a.Responsible, a.ReviewNote, a.Version, a.Amount, now, now)
	if err != nil {
		return err
	}
	a.ID, _ = result.LastInsertId()
	a.CreatedAt = now
	a.UpdatedAt = now
	return nil
}

func (r *ActorScheduleRepository) GetByID(id int64) (*models.ActorSchedule, error) {
	a := &models.ActorSchedule{}
	query := `SELECT id, code, name, status, responsible, review_note, version, amount, created_at, updated_at 
	          FROM actor_schedules WHERE id = ?`
	err := r.db.QueryRow(query, id).Scan(&a.ID, &a.Code, &a.Name, &a.Status, &a.Responsible, &a.ReviewNote, &a.Version, &a.Amount, &a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return a, nil
}

func (r *ActorScheduleRepository) GetByCode(code string) (*models.ActorSchedule, error) {
	a := &models.ActorSchedule{}
	query := `SELECT id, code, name, status, responsible, review_note, version, amount, created_at, updated_at 
	          FROM actor_schedules WHERE code = ?`
	err := r.db.QueryRow(query, code).Scan(&a.ID, &a.Code, &a.Name, &a.Status, &a.Responsible, &a.ReviewNote, &a.Version, &a.Amount, &a.CreatedAt, &a.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return a, nil
}

func (r *ActorScheduleRepository) List(filter map[string]interface{}, page, limit int, sortBy, sortDir string) ([]models.ActorSchedule, int64, error) {
	baseQuery := `SELECT id, code, name, status, responsible, review_note, version, amount, created_at, updated_at FROM actor_schedules`
	countQuery := `SELECT COUNT(*) FROM actor_schedules`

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

	var items []models.ActorSchedule
	for rows.Next() {
		var a models.ActorSchedule
		err := rows.Scan(&a.ID, &a.Code, &a.Name, &a.Status, &a.Responsible, &a.ReviewNote, &a.Version, &a.Amount, &a.CreatedAt, &a.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, a)
	}

	return items, total, nil
}

func (r *ActorScheduleRepository) Update(id int64, a *models.ActorSchedule) error {
	query := `UPDATE actor_schedules SET name = ?, status = ?, responsible = ?, review_note = ?, version = ?, amount = ?, updated_at = ? WHERE id = ?`
	now := time.Now()
	_, err := r.db.Exec(query, a.Name, a.Status, a.Responsible, a.ReviewNote, a.Version, a.Amount, now, id)
	if err != nil {
		return err
	}
	a.UpdatedAt = now
	return nil
}

func (r *ActorScheduleRepository) Delete(id int64) error {
	_, err := r.db.Exec("DELETE FROM actor_schedules WHERE id = ?", id)
	return err
}

func (r *ActorScheduleRepository) CheckConflict(actorCode string, startTime, endTime time.Time) (bool, string, error) {
	return false, "", nil
}