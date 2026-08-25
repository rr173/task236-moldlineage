package store

import (
	"database/sql"
	"time"

	"task236-moldlineage/internal/model"
)

// FeatureStore 钱币特征持久化。
type FeatureStore struct{ db *sql.DB }

// NewFeatureStore 构造特征存储。
func NewFeatureStore(db *sql.DB) *FeatureStore { return &FeatureStore{db: db} }

// Create 写入一个特征，返回带 ID 的实体。
func (s *FeatureStore) Create(f *model.CoinFeature) (*model.CoinFeature, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := s.db.Exec(
		`INSERT INTO coin_features (observation_id, kind, x, y, angle, scale, status, reason, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		f.ObservationID, f.Kind, f.X, f.Y, f.Angle, f.Scale, string(f.Status), f.Reason, now)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	f.ID = id
	f.CreatedAt = parseTime(now)
	return f, nil
}

// Get 按 ID 获取特征。
func (s *FeatureStore) Get(id int64) (*model.CoinFeature, error) {
	row := s.db.QueryRow(
		`SELECT id, observation_id, kind, x, y, angle, scale, status, reason, created_at FROM coin_features WHERE id = ?`, id)
	return scanFeature(row)
}

// ListByObservation 列出某观察的全部特征。
func (s *FeatureStore) ListByObservation(obsID int64) ([]model.CoinFeature, error) {
	rows, err := s.db.Query(
		`SELECT id, observation_id, kind, x, y, angle, scale, status, reason, created_at FROM coin_features WHERE observation_id = ? ORDER BY id ASC`, obsID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.CoinFeature
	for rows.Next() {
		f, err := scanFeatureRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *f)
	}
	return out, rows.Err()
}

// SetStatus 设置特征状态（校验/排除）。
func (s *FeatureStore) SetStatus(id int64, st model.FeatureStatus, reason string) error {
	f, err := s.Get(id)
	if err != nil {
		return err
	}
	if f.Status != model.FeatureStatusExcluded && !f.Status.CanTransitionTo(st) {
		return model.ErrConflict
	}
	_, err = s.db.Exec(
		`UPDATE coin_features SET status = ?, reason = ? WHERE id = ?`, string(st), reason, id)
	return err
}

// CountByStatus 按状态统计特征数（供自检）。
func (s *FeatureStore) CountByStatus(st model.FeatureStatus) (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM coin_features WHERE status = ?`, string(st)).Scan(&n)
	return n, err
}

func scanFeature(row *sql.Row) (*model.CoinFeature, error) {
	var f model.CoinFeature
	var status, createdAt string
	if err := row.Scan(&f.ID, &f.ObservationID, &f.Kind, &f.X, &f.Y, &f.Angle, &f.Scale, &status, &f.Reason, &createdAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, model.ErrNotFound
		}
		return nil, err
	}
	f.Status = model.FeatureStatus(status)
	f.CreatedAt = parseTime(createdAt)
	return &f, nil
}

func scanFeatureRow(rows *sql.Rows) (*model.CoinFeature, error) {
	var f model.CoinFeature
	var status, createdAt string
	if err := rows.Scan(&f.ID, &f.ObservationID, &f.Kind, &f.X, &f.Y, &f.Angle, &f.Scale, &status, &f.Reason, &createdAt); err != nil {
		return nil, err
	}
	f.Status = model.FeatureStatus(status)
	f.CreatedAt = parseTime(createdAt)
	return &f, nil
}
