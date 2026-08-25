// Package lineage 维护共享模具候选关系与谱系快照的发布/替代。
package lineage

import (
	"errors"
	"fmt"
	"strings"

	"task236-moldlineage/internal/model"
	"task236-moldlineage/internal/store"
)

// Service 谱系（模具关系 + 快照）服务。
type Service struct {
	relations *store.RelationStore
	snapshots *store.SnapshotStore
	batches   *store.BatchStore
}

// NewService 构造谱系服务。
func NewService(relations *store.RelationStore, snapshots *store.SnapshotStore, batches *store.BatchStore) *Service {
	return &Service{relations: relations, snapshots: snapshots, batches: batches}
}

// UpsertRelation 写入/更新一对钱币的模具关系。
func (s *Service) UpsertRelation(r *model.MoldRelation) (*model.MoldRelation, error) {
	if r == nil || r.ObsA == r.ObsB || r.EvidenceCount < 0 || r.MutualCount < 0 {
		return nil, fmt.Errorf("%w: invalid relation identity or evidence", model.ErrInvalid)
	}
	b, err := s.batches.Get(r.BatchID)
	if err != nil {
		return nil, err
	}
	if b.Status == model.BatchStatusSealed {
		return nil, fmt.Errorf("%w: batch %d sealed", model.ErrLocked, r.BatchID)
	}
	r.ObsA, r.ObsB = ordered(r.ObsA, r.ObsB)
	return s.relations.Upsert(r)
}

// GetRelation 获取关系。
func (s *Service) GetRelation(batchID, obsA, obsB int64) (*model.MoldRelation, error) {
	return s.relations.Get(batchID, obsA, obsB)
}

// ListRelations 列出某批次全部关系。
func (s *Service) ListRelations(batchID int64) ([]model.MoldRelation, error) {
	return s.relations.ListByBatch(batchID)
}

// Confirm 确认同模关系（须证据数 > 互斥数）。
func (s *Service) Confirm(batchID, obsA, obsB int64) error {
	if err := s.ensureMutableBatch(batchID); err != nil {
		return err
	}
	r, err := s.relations.Get(batchID, obsA, obsB)
	if err != nil {
		return err
	}
	if r.EvidenceCount <= r.MutualCount {
		return fmt.Errorf("%w: cannot confirm, evidence(%d) <= mutual(%d)", model.ErrConflict, r.EvidenceCount, r.MutualCount)
	}
	if !r.Status.CanTransitionTo(model.RelationStatusConfirmed) {
		return fmt.Errorf("%w: relation is already decided", model.ErrConflict)
	}
	r.Status = model.RelationStatusConfirmed
	r.Score = confirmScore(r.EvidenceCount, r.MutualCount)
	_, err = s.relations.ApplyDecision(r)
	return err
}

// Reject 否决关系（证据不足或矛盾）。
func (s *Service) Reject(batchID, obsA, obsB int64) error {
	if err := s.ensureMutableBatch(batchID); err != nil {
		return err
	}
	r, err := s.relations.Get(batchID, obsA, obsB)
	if err != nil {
		return err
	}
	if !r.Status.CanTransitionTo(model.RelationStatusRejected) {
		return fmt.Errorf("%w: relation is already decided", model.ErrConflict)
	}
	r.Status = model.RelationStatusRejected
	_, err = s.relations.ApplyDecision(r)
	return err
}

// MarkMutual 标记两关系互斥（同一处痕迹对应到不同铸造源）。
func (s *Service) MarkMutual(batchID, obsA, obsB int64) error {
	if err := s.ensureMutableBatch(batchID); err != nil {
		return err
	}
	r, err := s.relations.Get(batchID, obsA, obsB)
	if err == nil && !r.Status.CanAccumulateMutual() {
		return fmt.Errorf("%w: relation is already decided", model.ErrConflict)
	}
	if err != nil && !errors.Is(err, model.ErrNotFound) {
		return err
	}
	_, err = s.relations.IncrementMutual(batchID, obsA, obsB)
	return err
}

// CreateSnapshot 为某批次创建谱系快照草稿。
func (s *Service) CreateSnapshot(batchID int64, name string, parentID *int64, relationCount int) (*model.LineageSnapshot, error) {
	b, err := s.batches.Get(batchID)
	if err != nil {
		return nil, err
	}
	if b.Status != model.BatchStatusPublished {
		return nil, fmt.Errorf("%w: batch must be published before snapshot", model.ErrConflict)
	}
	if strings.TrimSpace(name) == "" || relationCount < 0 {
		return nil, fmt.Errorf("%w: snapshot name and relation count are required", model.ErrInvalid)
	}
	confirmed, err := s.relations.CountByStatus(batchID, model.RelationStatusConfirmed)
	if err != nil {
		return nil, err
	}
	if relationCount > confirmed {
		return nil, fmt.Errorf("%w: snapshot contains %d relations but only %d are confirmed", model.ErrConflict, relationCount, confirmed)
	}
	if parentID != nil {
		parent, err := s.snapshots.Get(*parentID)
		if err != nil {
			return nil, err
		}
		if parent.BatchID != batchID || !parent.Status.CanBeParent() {
			return nil, fmt.Errorf("%w: invalid snapshot parent", model.ErrConflict)
		}
	}
	return s.snapshots.Create(batchID, strings.TrimSpace(name), parentID, relationCount)
}

// PublishSnapshot 发布快照并将同批次其它已发布快照标记为替代。
// 发布是单向的：已发布或已被替代的快照不可再次发布，避免覆盖 published_at 与发布历史。
func (s *Service) PublishSnapshot(id int64) error {
	snap, err := s.snapshots.Get(id)
	if err != nil {
		return err
	}
	if !snap.Status.CanTransitionTo(model.SnapshotStatusPublished) {
		return fmt.Errorf("%w: snapshot is already published or superseded", model.ErrLocked)
	}
	if err := s.ensureMutableBatch(snap.BatchID); err != nil {
		return err
	}
	confirmed, err := s.relations.CountByStatus(snap.BatchID, model.RelationStatusConfirmed)
	if err != nil {
		return err
	}
	if snap.RelationCount > confirmed {
		return fmt.Errorf("%w: confirmed relation count changed", model.ErrConflict)
	}
	return s.snapshots.Publish(id)
}

// SupersedeSnapshot 将快照标记为替代。
// 仅已发布快照可被替代；替代后该快照进入终态，其发布历史随之冻结。
func (s *Service) SupersedeSnapshot(id int64) error {
	snap, err := s.snapshots.Get(id)
	if err != nil {
		return err
	}
	if !snap.Status.CanTransitionTo(model.SnapshotStatusSuperseded) {
		return fmt.Errorf("%w: only published snapshots can be superseded", model.ErrConflict)
	}
	return s.snapshots.Supersede(id)
}

// ListSnapshots 列出某批次快照。
func (s *Service) ListSnapshots(batchID int64) ([]model.LineageSnapshot, error) {
	return s.snapshots.ListByBatch(batchID)
}

func confirmScore(evidence, mutual int) float64 {
	total := evidence + mutual
	if total == 0 {
		return 0
	}
	return float64(evidence) / float64(total)
}

func (s *Service) ensureMutableBatch(batchID int64) error {
	b, err := s.batches.Get(batchID)
	if err != nil {
		return err
	}
	if !b.Status.CanImport() {
		return fmt.Errorf("%w: batch %d is sealed", model.ErrLocked, batchID)
	}
	return nil
}

func ordered(a, b int64) (int64, int64) {
	if a <= b {
		return a, b
	}
	return b, a
}
