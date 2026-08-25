package store

import (
	"database/sql"
	"time"

	"task236-moldlineage/internal/model"
)

// BatchStore 观察批次持久化。
type BatchStore struct{ db *sql.DB }

// NewBatchStore 构造批次存储。
func NewBatchStore(db *sql.DB) *BatchStore { return &BatchStore{db: db} }

// Create 创建观察批次，返回带 ID 与时间的实体。
func (s *BatchStore) Create(name, source string) (*model.ObservationBatch, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := s.db.Exec(
		`INSERT INTO observation_batches (name, status, source, created_at) VALUES (?, ?, ?, ?)`,
		name, string(model.BatchStatusRecording), source, now)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return &model.ObservationBatch{
		ID: id, Name: name, Status: model.BatchStatusRecording,
		Source: source, CreatedAt: parseTime(now),
	}, nil
}

// Get 按 ID 获取批次。
func (s *BatchStore) Get(id int64) (*model.ObservationBatch, error) {
	row := s.db.QueryRow(
		`SELECT id, name, status, source, created_at, published_at, sealed_at FROM observation_batches WHERE id = ?`, id)
	var b model.ObservationBatch
	var status, createdAt string
	var pub, sealed sql.NullString
	if err := row.Scan(&b.ID, &b.Name, &status, &b.Source, &createdAt, &pub, &sealed); err != nil {
		if err == sql.ErrNoRows {
			return nil, model.ErrNotFound
		}
		return nil, err
	}
	b.Status = model.BatchStatus(status)
	b.CreatedAt = parseTime(createdAt)
	b.PublishedAt = optTime(pub.String)
	b.SealedAt = optTime(sealed.String)
	return &b, nil
}

// List 列出全部批次（按 ID 升序）。
func (s *BatchStore) List() ([]model.ObservationBatch, error) {
	rows, err := s.db.Query(
		`SELECT id, name, status, source, created_at, published_at, sealed_at FROM observation_batches ORDER BY id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.ObservationBatch
	for rows.Next() {
		var b model.ObservationBatch
		var status, createdAt string
		var pub, sealed sql.NullString
		if err := rows.Scan(&b.ID, &b.Name, &status, &b.Source, &createdAt, &pub, &sealed); err != nil {
			return nil, err
		}
		b.Status = model.BatchStatus(status)
		b.CreatedAt = parseTime(createdAt)
		b.PublishedAt = optTime(pub.String)
		b.SealedAt = optTime(sealed.String)
		out = append(out, b)
	}
	return out, rows.Err()
}

// SetStatus 设置批次状态，并记录发布/封存时间。
func (s *BatchStore) SetStatus(id int64, st model.BatchStatus) error {
	b, err := s.Get(id)
	if err != nil {
		return err
	}
	if st == model.BatchStatusSealed && b.Status == model.BatchStatusSealed {
		return model.ErrConflict
	}
	var pub, sealed interface{}
	now := time.Now().UTC().Format(time.RFC3339)
	switch st {
	case model.BatchStatusPublished:
		pub = now
	case model.BatchStatusSealed:
		sealed = now
	}
	_, err = s.db.Exec(
		`UPDATE observation_batches SET status = ?, published_at = COALESCE(?, published_at), sealed_at = COALESCE(?, sealed_at) WHERE id = ?`,
		string(st), pub, sealed, id)
	return err
}

// Count 统计批次数量（供自检）。
func (s *BatchStore) Count() (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM observation_batches`).Scan(&n)
	return n, err
}
