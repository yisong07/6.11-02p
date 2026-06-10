package repositories

import (
	"database/sql"
	"fmt"
	"time"

	"shortvideo-script-api/src/models"
)

type RuleConfigRepository struct {
	db *sql.DB
}

func NewRuleConfigRepository(db *sql.DB) *RuleConfigRepository {
	return &RuleConfigRepository{db: db}
}

func (r *RuleConfigRepository) Create(rc *models.RuleConfig) error {
	query := `INSERT INTO rule_configs (rule_name, rule_type, weight, threshold, version, active, start_time, end_time, created_at, updated_at) 
	          VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	now := time.Now()
	result, err := r.db.Exec(query, rc.RuleName, rc.RuleType, rc.Weight, rc.Threshold, rc.Version, rc.Active, rc.StartTime, rc.EndTime, now, now)
	if err != nil {
		return err
	}
	rc.ID, _ = result.LastInsertId()
	rc.CreatedAt = now
	rc.UpdatedAt = now
	return nil
}

func (r *RuleConfigRepository) GetByID(id int64) (*models.RuleConfig, error) {
	rc := &models.RuleConfig{}
	query := `SELECT id, rule_name, rule_type, weight, threshold, version, active, start_time, end_time, created_at, updated_at 
	          FROM rule_configs WHERE id = ?`
	err := r.db.QueryRow(query, id).Scan(&rc.ID, &rc.RuleName, &rc.RuleType, &rc.Weight, &rc.Threshold, &rc.Version, &rc.Active, &rc.StartTime, &rc.EndTime, &rc.CreatedAt, &rc.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return rc, nil
}

func (r *RuleConfigRepository) GetByName(ruleName string) (*models.RuleConfig, error) {
	rc := &models.RuleConfig{}
	query := `SELECT id, rule_name, rule_type, weight, threshold, version, active, start_time, end_time, created_at, updated_at 
	          FROM rule_configs WHERE rule_name = ? AND active = 1 ORDER BY version DESC LIMIT 1`
	err := r.db.QueryRow(query, ruleName).Scan(&rc.ID, &rc.RuleName, &rc.RuleType, &rc.Weight, &rc.Threshold, &rc.Version, &rc.Active, &rc.StartTime, &rc.EndTime, &rc.CreatedAt, &rc.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return rc, nil
}

func (r *RuleConfigRepository) List(filter map[string]interface{}, page, limit int, sortBy, sortDir string) ([]models.RuleConfig, int64, error) {
	baseQuery := `SELECT id, rule_name, rule_type, weight, threshold, version, active, start_time, end_time, created_at, updated_at FROM rule_configs`
	countQuery := `SELECT COUNT(*) FROM rule_configs`

	whereClause := ""
	args := []interface{}{}

	if ruleName, ok := filter["rule_name"].(string); ok && ruleName != "" {
		whereClause = " WHERE rule_name LIKE ?"
		args = append(args, "%"+ruleName+"%")
	}
	if ruleType, ok := filter["rule_type"].(string); ok && ruleType != "" {
		if whereClause == "" {
			whereClause = " WHERE rule_type = ?"
		} else {
			whereClause += " AND rule_type = ?"
		}
		args = append(args, ruleType)
	}
	if active, ok := filter["active"].(bool); ok {
		if whereClause == "" {
			whereClause = " WHERE active = ?"
		} else {
			whereClause += " AND active = ?"
		}
		if active {
			args = append(args, 1)
		} else {
			args = append(args, 0)
		}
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

	var items []models.RuleConfig
	for rows.Next() {
		var rc models.RuleConfig
		err := rows.Scan(&rc.ID, &rc.RuleName, &rc.RuleType, &rc.Weight, &rc.Threshold, &rc.Version, &rc.Active, &rc.StartTime, &rc.EndTime, &rc.CreatedAt, &rc.UpdatedAt)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, rc)
	}

	return items, total, nil
}

func (r *RuleConfigRepository) Update(id int64, rc *models.RuleConfig) error {
	query := `UPDATE rule_configs SET rule_name = ?, rule_type = ?, weight = ?, threshold = ?, version = ?, active = ?, start_time = ?, end_time = ?, updated_at = ? WHERE id = ?`
	now := time.Now()
	_, err := r.db.Exec(query, rc.RuleName, rc.RuleType, rc.Weight, rc.Threshold, rc.Version, rc.Active, rc.StartTime, rc.EndTime, now, id)
	if err != nil {
		return err
	}
	rc.UpdatedAt = now
	return nil
}

func (r *RuleConfigRepository) Delete(id int64) error {
	_, err := r.db.Exec("DELETE FROM rule_configs WHERE id = ?", id)
	return err
}

func (r *RuleConfigRepository) GetActiveRules() ([]models.RuleConfig, error) {
	query := `SELECT id, rule_name, rule_type, weight, threshold, version, active, start_time, end_time, created_at, updated_at 
	          FROM rule_configs WHERE active = 1 AND (start_time IS NULL OR start_time <= ?) AND (end_time IS NULL OR end_time >= ?)`
	now := time.Now()
	rows, err := r.db.Query(query, now, now)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []models.RuleConfig
	for rows.Next() {
		var rc models.RuleConfig
		err := rows.Scan(&rc.ID, &rc.RuleName, &rc.RuleType, &rc.Weight, &rc.Threshold, &rc.Version, &rc.Active, &rc.StartTime, &rc.EndTime, &rc.CreatedAt, &rc.UpdatedAt)
		if err != nil {
			return nil, err
		}
		items = append(items, rc)
	}

	return items, nil
}