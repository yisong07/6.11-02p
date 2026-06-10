package database

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

func Init(dbPath string) error {
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create database directory: %w", err)
	}

	var err error
	DB, err = sql.Open("sqlite3", dbPath)
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}

	if err = DB.Ping(); err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}

	if err = runMigrations(); err != nil {
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	return nil
}

func Close() error {
	if DB != nil {
		return DB.Close()
	}
	return nil
}

func Reset(dbPath string) error {
	if err := Close(); err != nil {
		return err
	}

	if _, err := os.Stat(dbPath); err == nil {
		if err = os.Remove(dbPath); err != nil {
			return fmt.Errorf("failed to remove database file: %w", err)
		}
	}

	return Init(dbPath)
}

func runMigrations() error {
	migrations := []string{
		createScriptParagraphTable,
		createStoryboardCardTable,
		createSceneTable,
		createPropListTable,
		createActorScheduleTable,
		createDeliveryClipTable,
		createReshootRequestTable,
		createShortVideoRecordTable,
		createAuditSnapshotTable,
		createRuleConfigTable,
	}

	for _, migration := range migrations {
		if _, err := DB.Exec(migration); err != nil {
			return fmt.Errorf("failed to execute migration: %w", err)
		}
	}

	return nil
}

const createScriptParagraphTable = `
CREATE TABLE IF NOT EXISTS script_paragraphs (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	code TEXT UNIQUE NOT NULL,
	name TEXT NOT NULL,
	status TEXT NOT NULL DEFAULT 'pending',
	responsible TEXT NOT NULL,
	deadline DATETIME NOT NULL,
	source_channel TEXT NOT NULL,
	risk_level TEXT NOT NULL DEFAULT 'low',
	created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);`

const createStoryboardCardTable = `
CREATE TABLE IF NOT EXISTS storyboard_cards (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	code TEXT UNIQUE NOT NULL,
	name TEXT NOT NULL,
	status TEXT NOT NULL DEFAULT 'pending',
	responsible TEXT NOT NULL,
	source_channel TEXT NOT NULL,
	risk_level TEXT NOT NULL DEFAULT 'low',
	conclusion TEXT,
	created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);`

const createSceneTable = `
CREATE TABLE IF NOT EXISTS scenes (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	code TEXT UNIQUE NOT NULL,
	name TEXT NOT NULL,
	status TEXT NOT NULL DEFAULT 'pending',
	responsible TEXT NOT NULL,
	risk_level TEXT NOT NULL DEFAULT 'low',
	conclusion TEXT,
	review_note TEXT,
	created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);`

const createPropListTable = `
CREATE TABLE IF NOT EXISTS prop_lists (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	code TEXT UNIQUE NOT NULL,
	name TEXT NOT NULL,
	status TEXT NOT NULL DEFAULT 'pending',
	responsible TEXT NOT NULL,
	conclusion TEXT,
	review_note TEXT,
	version INTEGER DEFAULT 1,
	created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);`

const createActorScheduleTable = `
CREATE TABLE IF NOT EXISTS actor_schedules (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	code TEXT UNIQUE NOT NULL,
	name TEXT NOT NULL,
	status TEXT NOT NULL DEFAULT 'pending',
	responsible TEXT NOT NULL,
	review_note TEXT,
	version INTEGER DEFAULT 1,
	amount REAL DEFAULT 0,
	created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);`

const createDeliveryClipTable = `
CREATE TABLE IF NOT EXISTS delivery_clips (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	code TEXT UNIQUE NOT NULL,
	name TEXT NOT NULL,
	status TEXT NOT NULL DEFAULT 'pending',
	responsible TEXT NOT NULL,
	version INTEGER DEFAULT 1,
	amount REAL DEFAULT 0,
	evidence TEXT,
	created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);`

const createReshootRequestTable = `
CREATE TABLE IF NOT EXISTS reshoot_requests (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	code TEXT UNIQUE NOT NULL,
	name TEXT NOT NULL,
	status TEXT NOT NULL DEFAULT 'pending',
	responsible TEXT NOT NULL,
	amount REAL DEFAULT 0,
	evidence TEXT,
	created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);`

const createShortVideoRecordTable = `
CREATE TABLE IF NOT EXISTS short_video_records (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	code TEXT UNIQUE NOT NULL,
	name TEXT NOT NULL,
	status TEXT NOT NULL DEFAULT 'pending',
	responsible TEXT NOT NULL,
	evidence TEXT,
	created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);`

const createAuditSnapshotTable = `
CREATE TABLE IF NOT EXISTS audit_snapshots (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	entity_type TEXT NOT NULL,
	entity_id INTEGER NOT NULL,
	old_value TEXT,
	new_value TEXT,
	operation TEXT NOT NULL,
	reason TEXT,
	conclusion TEXT,
	operator TEXT NOT NULL,
	rollback_hint TEXT,
	created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);`

const createRuleConfigTable = `
CREATE TABLE IF NOT EXISTS rule_configs (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	rule_name TEXT NOT NULL,
	rule_type TEXT NOT NULL,
	weight REAL DEFAULT 1.0,
	threshold REAL DEFAULT 0.0,
	version INTEGER DEFAULT 1,
	active BOOLEAN DEFAULT 1,
	start_time DATETIME,
	end_time DATETIME,
	created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
	updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);`