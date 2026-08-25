package store

import (
	"database/sql"
	"time"

	"task236-moldlineage/internal/model"
)

// ObservationStore 钱币观察持久化，支持指纹幂等。
type ObservationStore struct{ db *sql.DB }

// NewObservationStore 构造观察存储。
func NewObservationStore(db *sql.DB) *ObservationStore { return &ObservationStore{db: db} }

// Create 导入一枚钱币观察；指纹冲突返回 model.ErrDuplicate。
func (s *ObservationStore) Create(o *model.CoinObservation) (*model.CoinObservation, error) {
	var status string
	if err := s.db.QueryRow(`SELECT status FROM observation_batches WHERE id = ?`, o.BatchID).Scan(&status); err != nil {
		return nil, err
	}
	if !model.BatchStatus(status).CanImport() {
		return nil, model.ErrLocked
	}
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := s.db.Exec(
		`INSERT INTO coin_observations (batch_id, fingerprint, denomination, weight, weight_err, diameter, diameter_err, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		o.BatchID, o.Fingerprint, o.Denomination, o.Weight, o.WeightErr, o.Diameter, o.DiameterErr, now)
	if isUniqueViolation(err) {
		return nil, model.ErrDuplicate
	}
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	o.ID = id
	o.CreatedAt = parseTime(now)
	return o, nil
}

// Get 按 ID 获取观察。
func (s *ObservationStore) Get(id int64) (*model.CoinObservation, error) {
	row := s.db.QueryRow(
		`SELECT id, batch_id, fingerprint, denomination, weight, weight_err, diameter, diameter_err, created_at FROM coin_observations WHERE id = ?`, id)
	var o model.CoinObservation
	var createdAt string
	if err := row.Scan(&o.ID, &o.BatchID, &o.Fingerprint, &o.Denomination, &o.Weight, &o.WeightErr, &o.Diameter, &o.DiameterErr, &createdAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, model.ErrNotFound
		}
		return nil, err
	}
	o.CreatedAt = parseTime(createdAt)
	return &o, nil
}

// ListByBatch 列出某批次全部观察。
func (s *ObservationStore) ListByBatch(batchID int64) ([]model.CoinObservation, error) {
	rows, err := s.db.Query(
		`SELECT id, batch_id, fingerprint, denomination, weight, weight_err, diameter, diameter_err, created_at FROM coin_observations WHERE batch_id = ? ORDER BY id ASC`, batchID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.CoinObservation
	for rows.Next() {
		var o model.CoinObservation
		var createdAt string
		if err := rows.Scan(&o.ID, &o.BatchID, &o.Fingerprint, &o.Denomination, &o.Weight, &o.WeightErr, &o.Diameter, &o.DiameterErr, &createdAt); err != nil {
			return nil, err
		}
		o.CreatedAt = parseTime(createdAt)
		out = append(out, o)
	}
	return out, rows.Err()
}

// CountByBatch 统计某批次观察数。
func (s *ObservationStore) CountByBatch(batchID int64) (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM coin_observations WHERE batch_id = ?`, batchID).Scan(&n)
	return n, err
}

// BelongsToBatch 验证观察是否属于指定批次，防止跨批次推断污染谱系。
func (s *ObservationStore) BelongsToBatch(obsID, batchID int64) (bool, error) {
	var found int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM coin_observations WHERE id = ? AND batch_id = ?`, obsID, batchID).Scan(&found)
	return found == 1, err
}

func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	return containsAny(err.Error(), "UNIQUE constraint failed", "duplicate key")
}
