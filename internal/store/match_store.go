package store

import (
	"database/sql"
	"time"

	"task236-moldlineage/internal/model"
)

// MatchStore 痕迹对齐匹配结果持久化。
type MatchStore struct{ db *sql.DB }

// NewMatchStore 构造匹配存储。
func NewMatchStore(db *sql.DB) *MatchStore { return &MatchStore{db: db} }

// Create 写入一对特征对齐结果；唯一键冲突则忽略。
func (s *MatchStore) Create(m *model.MatchResult) (*model.MatchResult, error) {
	if m == nil || m.FeatureA == 0 || m.FeatureB == 0 || m.FeatureA == m.FeatureB {
		return nil, model.ErrInvalid
	}
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := s.db.Exec(
		`INSERT OR IGNORE INTO match_results
		 (batch_id, obs_a, obs_b, feature_a, feature_b, rotation, scale, tx, ty, residual, stable, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		m.BatchID, m.ObsA, m.ObsB, m.FeatureA, m.FeatureB,
		m.Transform.Rotation, m.Transform.Scale, m.Transform.Tx, m.Transform.Ty,
		m.Residual, boolToInt(m.Stable), now)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	m.ID = id
	m.CreatedAt = parseTime(now)
	return m, nil
}

// ListStableByPair 列出某对钱币的全部稳定对齐结果。
func (s *MatchStore) ListStableByPair(obsA, obsB int64) ([]model.MatchResult, error) {
	rows, err := s.db.Query(
		`SELECT id, batch_id, obs_a, obs_b, feature_a, feature_b, rotation, scale, tx, ty, residual, stable, created_at
		 FROM match_results WHERE ((obs_a = ? AND obs_b = ?) OR (obs_a = ? AND obs_b = ?)) AND stable = 1
		 ORDER BY residual ASC`, obsA, obsB, obsB, obsA)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.MatchResult
	for rows.Next() {
		m, err := scanMatch(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *m)
	}
	return out, rows.Err()
}

// CountByBatch 统计某批次匹配数。
func (s *MatchStore) CountByBatch(batchID int64) (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM match_results WHERE batch_id = ?`, batchID).Scan(&n)
	return n, err
}

func scanMatch(rows *sql.Rows) (*model.MatchResult, error) {
	var m model.MatchResult
	var rotation, scale, tx, ty float64
	var stable int
	var createdAt string
	if err := rows.Scan(&m.ID, &m.BatchID, &m.ObsA, &m.ObsB, &m.FeatureA, &m.FeatureB,
		&rotation, &scale, &tx, &ty, &m.Residual, &stable, &createdAt); err != nil {
		return nil, err
	}
	m.Transform = model.Transformation{Rotation: rotation, Scale: scale, Tx: tx, Ty: ty}
	m.Stable = stable == 1
	m.CreatedAt = parseTime(createdAt)
	return &m, nil
}
