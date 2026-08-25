package store

import (
	"database/sql"
	"time"

	"task236-moldlineage/internal/model"
)

// SnapshotStore 谱系快照持久化。
type SnapshotStore struct{ db *sql.DB }

// NewSnapshotStore 构造快照存储。
func NewSnapshotStore(db *sql.DB) *SnapshotStore { return &SnapshotStore{db: db} }

// Create 创建谱系快照（草稿）。
func (s *SnapshotStore) Create(batchID int64, name string, parentID *int64, relationCount int) (*model.LineageSnapshot, error) {
	if parentID != nil {
		var parentBatch int64
		var parentStatus string
		if err := s.db.QueryRow(`SELECT batch_id, status FROM lineage_snapshots WHERE id = ?`, *parentID).Scan(&parentBatch, &parentStatus); err != nil {
			if err == sql.ErrNoRows {
				return nil, model.ErrNotFound
			}
			return nil, err
		}
		if parentBatch != batchID || !model.SnapshotStatus(parentStatus).CanBeParent() {
			return nil, model.ErrConflict
		}
	}
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := s.db.Exec(
		`INSERT INTO lineage_snapshots (batch_id, name, status, parent_id, relation_count, created_at)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		batchID, name, string(model.SnapshotStatusDraft), parentID, relationCount, now)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return &model.LineageSnapshot{
		ID: id, BatchID: batchID, Name: name, Status: model.SnapshotStatusDraft,
		ParentID: parentID, RelationCount: relationCount, CreatedAt: parseTime(now),
	}, nil
}

// Get 按 ID 获取快照。
func (s *SnapshotStore) Get(id int64) (*model.LineageSnapshot, error) {
	row := s.db.QueryRow(
		`SELECT id, batch_id, name, status, parent_id, relation_count, created_at, published_at
		 FROM lineage_snapshots WHERE id = ?`, id)
	return scanSnapshot(row)
}

// ListByBatch 列出某批次快照（按 ID 降序）。
func (s *SnapshotStore) ListByBatch(batchID int64) ([]model.LineageSnapshot, error) {
	rows, err := s.db.Query(
		`SELECT id, batch_id, name, status, parent_id, relation_count, created_at, published_at
		 FROM lineage_snapshots WHERE batch_id = ? ORDER BY id DESC`, batchID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []model.LineageSnapshot
	for rows.Next() {
		snap, err := scanSnapshotRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *snap)
	}
	return out, rows.Err()
}

// Publish 发布快照，并将同批次其它已发布快照标记为替代。
//
// 发布是单向的：一旦某个快照进入 published（或被后续发布替代为 superseded），
// 其 published_at 即冻结，禁止再次发布，以保留同批次的发布历史。
// 第一个 UPDATE 仅改写状态、保留 published_at，使被替代快照仍留有它的发布时间。
func (s *SnapshotStore) Publish(id int64) error {
	now := time.Now().UTC().Format(time.RFC3339)
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var batchID int64
	var status string
	if err := tx.QueryRow(`SELECT batch_id, status FROM lineage_snapshots WHERE id = ?`, id).Scan(&batchID, &status); err != nil {
		if err == sql.ErrNoRows {
			return model.ErrNotFound
		}
		return err
	}
	if !model.SnapshotStatus(status).CanTransitionTo(model.SnapshotStatusPublished) {
		return model.ErrLocked
	}
	if _, err := tx.Exec(
		`UPDATE lineage_snapshots SET status = ? WHERE batch_id = ? AND status = ?`,
		string(model.SnapshotStatusSuperseded), batchID, string(model.SnapshotStatusPublished)); err != nil {
		return err
	}
	if _, err := tx.Exec(
		`UPDATE lineage_snapshots SET status = ?, published_at = ? WHERE id = ?`,
		string(model.SnapshotStatusPublished), now, id); err != nil {
		return err
	}
	return tx.Commit()
}

// Supersede 将某快照标记为替代。
func (s *SnapshotStore) Supersede(id int64) error {
	_, err := s.db.Exec(`UPDATE lineage_snapshots SET status = ? WHERE id = ?`,
		string(model.SnapshotStatusSuperseded), id)
	return err
}

// CountByBatch 统计某批次快照数。
func (s *SnapshotStore) CountByBatch(batchID int64) (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM lineage_snapshots WHERE batch_id = ?`, batchID).Scan(&n)
	return n, err
}

func scanSnapshot(row *sql.Row) (*model.LineageSnapshot, error) {
	var s model.LineageSnapshot
	var status string
	var parentID sql.NullInt64
	var createdAt string
	var publishedAt sql.NullString
	if err := row.Scan(&s.ID, &s.BatchID, &s.Name, &status, &parentID, &s.RelationCount, &createdAt, &publishedAt); err != nil {
		if err == sql.ErrNoRows {
			return nil, model.ErrNotFound
		}
		return nil, err
	}
	s.Status = model.SnapshotStatus(status)
	if parentID.Valid {
		p := parentID.Int64
		s.ParentID = &p
	}
	s.CreatedAt = parseTime(createdAt)
	s.PublishedAt = optTime(publishedAt.String)
	return &s, nil
}

func scanSnapshotRow(rows *sql.Rows) (*model.LineageSnapshot, error) {
	var s model.LineageSnapshot
	var status string
	var parentID sql.NullInt64
	var createdAt string
	var publishedAt sql.NullString
	if err := rows.Scan(&s.ID, &s.BatchID, &s.Name, &status, &parentID, &s.RelationCount, &createdAt, &publishedAt); err != nil {
		return nil, err
	}
	s.Status = model.SnapshotStatus(status)
	if parentID.Valid {
		p := parentID.Int64
		s.ParentID = &p
	}
	s.CreatedAt = parseTime(createdAt)
	s.PublishedAt = optTime(publishedAt.String)
	return &s, nil
}
