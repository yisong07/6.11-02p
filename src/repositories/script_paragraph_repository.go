package repositories

import (
	"database/sql"
	"fmt"
	"time"

	"shortvideo-script-api/src/models"
)

type ScriptParagraphRepository struct {
	db *sql.DB
}

func NewScriptParagraphRepository(db *sql.DB) *ScriptParagraphRepository {
	return &ScriptParagraphRepository{db: db}
}

func (r *ScriptParagraphRepository) Create(p *models.ScriptParagraph) error {
	query := `INSERT INTO script_paragraphs (code, name, status, responsible, deadline, source_channel, risk_level, created_at, updated_at) 
	          VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`
	now := time.Now()
	result, err := r.db.Exec(query, p.Code, p.Name, p.Status, p.Responsible, p.Deadline, p.SourceChannel, p.RiskLevel, now, now)
	if err != nil {
		return err
	}
	p.ID, _ = result.LastInsertId()
	p.CreatedAt = now
	p.UpdatedAt = now
	return nil
}

func (r *ScriptParagraphRepository) GetByID(id int64) (*models.ScriptParagraph, error) {
	p := &models.ScriptParagraph{}
	query := `SELECT id, code, name, status, responsible, deadline, source_channel, risk_level, created_at, updated_at 
	          FROM script_paragraphs WHERE id = ?`
	err := r.db.QueryRow(query, id).Scan(&p.ID, &p.Code, &p.Name, &p.Status, &p.Responsible, &p.Deadline, &p.SourceChannel, &p.RiskLevel, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return p, nil
}

func (r *ScriptParagraphRepository) GetByCode(code string) (*models.ScriptParagraph, error) {
	p := &models.ScriptParagraph{}
	query := `SELECT id, code, name, status, responsible, deadline, source_channel, risk_level, created_at, updated_at 
	          FROM script_paragraphs WHERE code = ?`
	err := r.db.QueryRow(query, code).Scan(&p.ID, &p.Code, &p.Name, &p.Status, &p.Responsible, &p.Deadline, &p.SourceChannel, &p.RiskLevel, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return p, nil
}

func (r *ScriptParagraphRepository) List(filter map[string]interface{}, page, limit int, sortBy, sortDir string) ([]models.ScriptParagraph, int64, error) {
	baseQuery := `SELECT id, code, name, status, responsible, deadline, source_channel, risk_level, created_at, updated_at FROM script_paragraphs`
	countQuery := `SELECT COUNT(*) FROM script_paragraphs`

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
	if riskLevel, ok := filter["risk_level"].(string); ok && riskLevel != "" {
		if whereClause == "" {
			whereClause = " WHERE risk_level = ?"
		} else {
			whereClause += " AND risk_level = ?"
		}
		args = append(args, riskLevel)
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

	var items []models.ScriptParagraph
	for rows.Next() {
		var p models.ScriptParagraph
		err := rows.Scan(&p.ID, &p.Code, &p.Name, &p.Status, &p.Responsible, &p.Deadline, &p.SourceChannel, &p.RiskLevel, &p.CreatedAt, &p.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, p)
	}

	return items, total, nil
}

func (r *ScriptParagraphRepository) Update(id int64, p *models.ScriptParagraph) error {
	query := `UPDATE script_paragraphs SET name = ?, status = ?, responsible = ?, deadline = ?, source_channel = ?, risk_level = ?, updated_at = ? WHERE id = ?`
	now := time.Now()
	_, err := r.db.Exec(query, p.Name, p.Status, p.Responsible, p.Deadline, p.SourceChannel, p.RiskLevel, now, id)
	if err != nil {
		return err
	}
	p.UpdatedAt = now
	return nil
}

func (r *ScriptParagraphRepository) Delete(id int64) error {
	_, err := r.db.Exec("DELETE FROM script_paragraphs WHERE id = ?", id)
	return err
}

func (r *ScriptParagraphRepository) CountByStatus(status string) (int64, error) {
	var count int64
	err := r.db.QueryRow("SELECT COUNT(*) FROM script_paragraphs WHERE status = ?", status).Scan(&count)
	return count, err
}

func (r *ScriptParagraphRepository) CountTotal() (int64, error) {
	var count int64
	err := r.db.QueryRow("SELECT COUNT(*) FROM script_paragraphs").Scan(&count)
	return count, err
}

func (r *ScriptParagraphRepository) CountByResponsible(responsible string) (int64, error) {
	var count int64
	err := r.db.QueryRow("SELECT COUNT(*) FROM script_paragraphs WHERE responsible = ?", responsible).Scan(&count)
	return count, err
}

func (r *ScriptParagraphRepository) CountByResponsibleAndStatus(responsible, status string) (int64, error) {
	var count int64
	err := r.db.QueryRow("SELECT COUNT(*) FROM script_paragraphs WHERE responsible = ? AND status = ?", responsible, status).Scan(&count)
	return count, err
}