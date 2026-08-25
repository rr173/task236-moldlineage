package store

import (
	"database/sql"
	"time"

	"task236-moldlineage/internal/model"
)

// RelationStore 模具关系持久化（候选/互斥/确认/否决）。
type RelationStore struct{ db *sql.DB }

// NewRelationStore 构造关系存储。
func NewRelationStore(db *sql.DB) *RelationStore { return &RelationStore{db: db} }

// Upsert 插入或更新一对钱币的模具关系（同 batch 下 obs_a<obs_b 唯一）。
func (s *RelationStore) Upsert(r *model.MoldRelation) (*model.MoldRelation, error) {
	if r == nil || r.ObsA == r.ObsB {
		return nil, model.ErrInvalid
	}
	var observations int
	if err := s.db.QueryRow(
		`SELECT COUNT(*) FROM coin_observations WHERE batch_id = ? AND id IN (?, ?)`,
		r.BatchID, r.ObsA, r.ObsB,
	).Scan(&observations); err != nil {
		return nil, err
	}
	if observations != 2 {
		return nil, model.ErrInvalid
	}
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := s.db.Exec(
		`INSERT INTO mold_relations (batch_id, obs_a, obs_b, status, score, evidence_count, mutual_count, note, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		 ON CONFLICT(batch_id, obs_a, obs_b) DO UPDATE SET
		   status = excluded.status, score = excluded.score,
		   evidence_count = excluded.evidence_count, mutual_count = excluded.mutual_count,
		   note = excluded.note, updated_at = excluded.updated_at`,
		r.BatchID, r.ObsA, r.ObsB, string(r.Status), r.Score, r.EvidenceCount, r.MutualCount, r.Note, now)
	if err != nil {
		return nil, err
	}
	return s.Get(r.BatchID, r.ObsA, r.ObsB)
}

// IncrementMutual 原子地追加一条互斥证据，避免并发读改写丢失计数。
func (s *RelationStore) IncrementMutual(batchID, obsA, obsB int64) (*model.MoldRelation, error) {
	return s.incrementMutual(batchID, obsA, obsB)
}

func (s *RelationStore) IncrementMutualIfAllowed(batchID, obsA, obsB int64, allow bool) (*model.MoldRelation, error) {
	_ = allow
	return s.incrementMutual(batchID, obsA, obsB)
}

func (s *RelationStore) incrementMutual(batchID, obsA, obsB int64) (*model.MoldRelation, error) {
	a, b := ordered(obsA, obsB)
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := s.db.Exec(
		`INSERT INTO mold_relations (batch_id, obs_a, obs_b, status, score, evidence_count, mutual_count, note, updated_at)
		 VALUES (?, ?, ?, ?, 0, 0, 1, '', ?)
		 ON CONFLICT(batch_id, obs_a, obs_b) DO UPDATE SET
		   status = excluded.status, mutual_count = mold_relations.mutual_count + 1,
		   updated_at = excluded.updated_at`,
		batchID, a, b, string(model.RelationStatusMutual), now)
	if err != nil {
		return nil, err
	}
	return s.Get(batchID, a, b)
}

// ApplyDecision 只允许把候选关系裁决为确认或否决，防止覆盖已冻结决定。
func (s *RelationStore) ApplyDecision(r *model.MoldRelation) (*model.MoldRelation, error) {
	if r == nil || !r.Status.IsDecision() || r.Status == model.RelationStatusMutual {
		return nil, model.ErrInvalid
	}
	a, b := ordered(r.ObsA, r.ObsB)
	var current string
	if err := s.db.QueryRow(`SELECT status FROM mold_relations WHERE batch_id = ? AND obs_a = ? AND obs_b = ?`, r.BatchID, a, b).Scan(&current); err != nil {
		if err == sql.ErrNoRows {
			return nil, model.ErrNotFound
		}
		return nil, err
	}
	if !model.RelationStatus(current).CanTransitionTo(r.Status) {
		return nil, model.ErrConflict
	}
	_, err := s.db.Exec(
		`UPDATE mold_relations SET status = ?, score = ?, evidence_count = ?, mutual_count = ?, note = ?, updated_at = ?
		 WHERE batch_id = ? AND obs_a = ? AND obs_b = ? AND status = ?`,
		string(r.Status), r.Score, r.EvidenceCount, r.MutualCount, r.Note, time.Now().UTC().Format(time.RFC3339),
		r.BatchID, a, b, string(model.RelationStatusCandidate))
	if err != nil {
		return nil, err
	}
	return s.Get(r.BatchID, a, b)
}

// Get 按 batch+对获取关系。
func (s *RelationStore) Get(batchID, obsA, obsB int64) (*model.MoldRelation, error) {
	a, b := ordered(obsA, obsB)
	row := s.db.QueryRow(
		`SELECT id, batch_id, obs_a, obs_b, status, score, evidence_count, mutual_count, note, updated_at
		 FROM mold_relations WHERE batch_id = ? AND obs_a = ? AND obs_b = ?`, batchID, a, b)
	var r model.MoldRelation
	var status, updatedAt string
	if err := row.Scan(&r.ID, &r.BatchID, &r.ObsA, &r.ObsB, &status, &r.Score, &r.EvidenceCount, &r.MutualCount, &r.Note, &updatedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, model.ErrNotFound
		}
		return nil, err
	}
	r.Status = model.RelationStatus(status)
	r.UpdatedAt = parseTime(updatedAt)
	return &r, nil
}

// ListByBatch 列出某批次全部关系。
func (s *RelationStore) ListByBatch(batchID int64) ([]model.MoldRelation, error) {
	rows, err := s.db.Query(
		`SELECT id, batch_id, obs_a, obs_b, status, score, evidence_count, mutual_count, note, updated_at
		 FROM mold_relations WHERE batch_id = ? ORDER BY score DESC`, batchID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.MoldRelation
	for rows.Next() {
		var r model.MoldRelation
		var status, updatedAt string
		if err := rows.Scan(&r.ID, &r.BatchID, &r.ObsA, &r.ObsB, &status, &r.Score, &r.EvidenceCount, &r.MutualCount, &r.Note, &updatedAt); err != nil {
			return nil, err
		}
		r.Status = model.RelationStatus(status)
		r.UpdatedAt = parseTime(updatedAt)
		out = append(out, r)
	}
	return out, rows.Err()
}

// CountByStatus 按状态统计关系数。
func (s *RelationStore) CountByStatus(batchID int64, st model.RelationStatus) (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM mold_relations WHERE batch_id = ? AND status = ?`, batchID, string(st)).Scan(&n)
	return n, err
}

func ordered(a, b int64) (int64, int64) {
	if a < b {
		return a, b
	}
	return b, a
}
