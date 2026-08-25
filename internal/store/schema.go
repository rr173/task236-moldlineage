// Package store 提供基于 modernc.org/sqlite 的持久化层与建表迁移。
package store

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

// Open 打开（或创建）SQLite 数据库并执行建表迁移，返回 *sql.DB。
func Open(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open sqlite %q: %w", path, err)
	}
	db.SetMaxOpenConns(1) // SQLite 单写者，避免写锁竞争
	if _, err := db.Exec(`PRAGMA foreign_keys = ON`); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("enable foreign keys: %w", err)
	}
	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping sqlite: %w", err)
	}
	if err := migrate(db); err != nil {
		_ = db.Close()
		return nil, err
	}
	return db, nil
}

func migrate(db *sql.DB) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS observation_batches (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			status TEXT NOT NULL,
			source TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL,
			published_at TEXT,
			sealed_at TEXT
		);`,
		`CREATE TABLE IF NOT EXISTS coin_observations (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			batch_id INTEGER NOT NULL,
			fingerprint TEXT NOT NULL UNIQUE,
			denomination TEXT NOT NULL DEFAULT '',
			weight REAL NOT NULL,
			weight_err REAL NOT NULL,
			diameter REAL NOT NULL,
			diameter_err REAL NOT NULL,
			created_at TEXT NOT NULL,
			FOREIGN KEY (batch_id) REFERENCES observation_batches(id)
		);`,
		`CREATE TABLE IF NOT EXISTS coin_features (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			observation_id INTEGER NOT NULL,
			kind TEXT NOT NULL,
			x REAL NOT NULL,
			y REAL NOT NULL,
			angle REAL NOT NULL,
			scale REAL NOT NULL,
			status TEXT NOT NULL,
			reason TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL,
			FOREIGN KEY (observation_id) REFERENCES coin_observations(id)
		);`,
		`CREATE TABLE IF NOT EXISTS match_results (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			batch_id INTEGER NOT NULL,
			obs_a INTEGER NOT NULL,
			obs_b INTEGER NOT NULL,
			feature_a INTEGER NOT NULL,
			feature_b INTEGER NOT NULL,
			rotation REAL NOT NULL,
			scale REAL NOT NULL,
			tx REAL NOT NULL,
			ty REAL NOT NULL,
			residual REAL NOT NULL,
			stable INTEGER NOT NULL,
			created_at TEXT NOT NULL,
			UNIQUE (obs_a, obs_b, feature_a, feature_b)
		);`,
		`CREATE TABLE IF NOT EXISTS mold_relations (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			batch_id INTEGER NOT NULL,
			obs_a INTEGER NOT NULL,
			obs_b INTEGER NOT NULL,
			status TEXT NOT NULL,
			score REAL NOT NULL,
			evidence_count INTEGER NOT NULL DEFAULT 0,
			mutual_count INTEGER NOT NULL DEFAULT 0,
			note TEXT NOT NULL DEFAULT '',
			updated_at TEXT NOT NULL,
			UNIQUE (batch_id, obs_a, obs_b)
		);`,
		`CREATE TABLE IF NOT EXISTS lineage_snapshots (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			batch_id INTEGER NOT NULL,
			name TEXT NOT NULL,
			status TEXT NOT NULL,
			parent_id INTEGER,
			relation_count INTEGER NOT NULL DEFAULT 0,
			created_at TEXT NOT NULL,
			published_at TEXT,
			FOREIGN KEY (batch_id) REFERENCES observation_batches(id),
			FOREIGN KEY (parent_id) REFERENCES lineage_snapshots(id)
		);`,
		`CREATE INDEX IF NOT EXISTS idx_obs_batch ON coin_observations(batch_id);`,
		`CREATE INDEX IF NOT EXISTS idx_feat_obs ON coin_features(observation_id);`,
		`CREATE INDEX IF NOT EXISTS idx_match_pair ON match_results(obs_a, obs_b);`,
		`CREATE INDEX IF NOT EXISTS idx_rel_batch ON mold_relations(batch_id);`,
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			return fmt.Errorf("migrate exec: %w", err)
		}
	}
	return nil
}
