package repositories

import (
	"database/sql"
	"fmt"
	"time"

	"shortvideo-script-api/src/models"
)

type StoryboardCardRepository struct {
	db *sql.DB
}

func NewStoryboardCardRepository(db *sql.DB) *StoryboardCardRepository {
	return &StoryboardCardRepository{db: db}
}

func (r *StoryboardCardRepository) Create(c *models.StoryboardCard) error {
	query := `INSERT INTO storyboard_cards (code, name, status, responsible, source_channel, risk_level, conclusion, created_at, updated_at) 
	          VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`
	now := time.Now()
	result, err := r.db.Exec(query, c.Code, c.Name, c.Status, c.Responsible, c.SourceChannel, c.RiskLevel, c.Conclusion, now, now)
	if err != nil {
		return err
	}
	c.ID, _ = result.LastInsertId()
	c.CreatedAt = now
	c.UpdatedAt = now
	return nil
}

func (r *StoryboardCardRepository) GetByID(id int64) (*models.StoryboardCard, error) {
	c := &models.StoryboardCard{}
	query := `SELECT id, code, name, status, responsible, source_channel, risk_level, conclusion, created_at, updated_at 
	          FROM storyboard_cards WHERE id = ?`
	err := r.db.QueryRow(query, id).Scan(&c.ID, &c.Code, &c.Name, &c.Status, &c.Responsible, &c.SourceChannel, &c.RiskLevel, &c.Conclusion, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return c, nil
}

func (r *StoryboardCardRepository) GetByCode(code string) (*models.StoryboardCard, error) {
	c := &models.StoryboardCard{}
	query := `SELECT id, code, name, status, responsible, source_channel, risk_level, conclusion, created_at, updated_at 
	          FROM storyboard_cards WHERE code = ?`
	err := r.db.QueryRow(query, code).Scan(&c.ID, &c.Code, &c.Name, &c.Status, &c.Responsible, &c.SourceChannel, &c.RiskLevel, &c.Conclusion, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return c, nil
}

func (r *StoryboardCardRepository) List(filter map[string]interface{}, page, limit int, sortBy, sortDir string) ([]models.StoryboardCard, int64, error) {
	baseQuery := `SELECT id, code, name, status, responsible, source_channel, risk_level, conclusion, created_at, updated_at FROM storyboard_cards`
	countQuery := `SELECT COUNT(*) FROM storyboard_cards`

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

	var items []models.StoryboardCard
	for rows.Next() {
		var c models.StoryboardCard
		err := rows.Scan(&c.ID, &c.Code, &c.Name, &c.Status, &c.Responsible, &c.SourceChannel, &c.RiskLevel, &c.Conclusion, &c.CreatedAt, &c.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, c)
	}

	return items, total, nil
}

func (r *StoryboardCardRepository) Update(id int64, c *models.StoryboardCard) error {
	query := `UPDATE storyboard_cards SET name = ?, status = ?, responsible = ?, source_channel = ?, risk_level = ?, conclusion = ?, updated_at = ? WHERE id = ?`
	now := time.Now()
	_, err := r.db.Exec(query, c.Name, c.Status, c.Responsible, c.SourceChannel, c.RiskLevel, c.Conclusion, now, id)
	if err != nil {
		return err
	}
	c.UpdatedAt = now
	return nil
}

func (r *StoryboardCardRepository) Delete(id int64) error {
	_, err := r.db.Exec("DELETE FROM storyboard_cards WHERE id = ?", id)
	return err
}

func (r *StoryboardCardRepository) CountByStatus(status string) (int64, error) {
	var count int64
	err := r.db.QueryRow("SELECT COUNT(*) FROM storyboard_cards WHERE status = ?", status).Scan(&count)
	return count, err
}

func (r *StoryboardCardRepository) CountTotal() (int64, error) {
	var count int64
	err := r.db.QueryRow("SELECT COUNT(*) FROM storyboard_cards").Scan(&count)
	return count, err
}

func (r *StoryboardCardRepository) CountByResponsible(responsible string) (int64, error) {
	var count int64
	err := r.db.QueryRow("SELECT COUNT(*) FROM storyboard_cards WHERE responsible = ?", responsible).Scan(&count)
	return count, err
}

func (r *StoryboardCardRepository) CountByResponsibleAndStatus(responsible, status string) (int64, error) {
	var count int64
	err := r.db.QueryRow("SELECT COUNT(*) FROM storyboard_cards WHERE responsible = ? AND status = ?", responsible, status).Scan(&count)
	return count, err
}