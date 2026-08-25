// Package observation 封装钱币观察批次的录入、状态流转与幂等导入。
package observation

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"

	"task236-moldlineage/internal/model"
	"task236-moldlineage/internal/store"
)

// Service 观察批次服务。
type Service struct {
	batches *store.BatchStore
	obs     *store.ObservationStore
}

// NewService 构造观察服务。
func NewService(batches *store.BatchStore, obs *store.ObservationStore) *Service {
	return &Service{batches: batches, obs: obs}
}

// CreateBatch 创建观察批次（录入中）。
func (s *Service) CreateBatch(name, source string) (*model.ObservationBatch, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, fmt.Errorf("%w: batch name required", model.ErrInvalid)
	}
	return s.batches.Create(name, source)
}

// GetBatch 获取批次。
func (s *Service) GetBatch(id int64) (*model.ObservationBatch, error) {
	return s.batches.Get(id)
}

// ListBatches 列出全部批次。
func (s *Service) ListBatches() ([]model.ObservationBatch, error) {
	return s.batches.List()
}

// Advance 推进批次状态：录入中→待推断→已发布；封存为独立终态。
func (s *Service) Advance(id int64) error {
	b, err := s.batches.Get(id)
	if err != nil {
		return err
	}
	var next model.BatchStatus
	switch b.Status {
	case model.BatchStatusRecording:
		next = model.BatchStatusPending
	case model.BatchStatusPending:
		next = model.BatchStatusPublished
	default:
		return fmt.Errorf("%w: cannot advance from %s", model.ErrConflict, b.Status)
	}
	if !b.Status.CanTransitionTo(next) {
		return fmt.Errorf("%w: invalid transition %s -> %s", model.ErrConflict, b.Status, next)
	}
	return s.batches.SetStatus(id, next)
}

// Seal 封存批次（终态，冻结证据权重）。
func (s *Service) Seal(id int64) error {
	b, err := s.batches.Get(id)
	if err != nil {
		return err
	}
	if !b.Status.CanTransitionTo(model.BatchStatusSealed) {
		return fmt.Errorf("%w: batch must be published before sealing (%s)", model.ErrLocked, b.Status)
	}
	return s.batches.SetStatus(id, model.BatchStatusSealed)
}

// ImportObservation 导入一枚钱币观察；指纹由内容哈希生成，冲突幂等拒绝。
func (s *Service) ImportObservation(batchID int64, denomination string, weight, weightErr, diameter, diameterErr float64) (*model.CoinObservation, error) {
	b, err := s.batches.Get(batchID)
	if err != nil {
		return nil, err
	}
	if b.Status == model.BatchStatusSealed && !b.Status.CanImport() {
		return nil, fmt.Errorf("%w: batch %d is sealed", model.ErrLocked, batchID)
	}
	denomination = strings.TrimSpace(denomination)
	if denomination == "" {
		return nil, fmt.Errorf("%w: denomination required", model.ErrInvalid)
	}
	if weight <= 0 || diameter <= 0 || weightErr < 0 || diameterErr < 0 {
		return nil, fmt.Errorf("%w: weight and diameter must be positive", model.ErrInvalid)
	}
	fp := Fingerprint(denomination, weight, diameter)
	o := &model.CoinObservation{
		BatchID:      batchID,
		Fingerprint:  fp,
		Denomination: denomination,
		Weight:       weight,
		WeightErr:    weightErr,
		Diameter:     diameter,
		DiameterErr:  diameterErr,
	}
	return s.obs.Create(o)
}

// Fingerprint 由观察关键字段生成稳定指纹（幂等键）。
func Fingerprint(denomination string, weight, diameter float64) string {
	raw := fmt.Sprintf("%s|%.4f|%.4f", strings.TrimSpace(denomination), weight, diameter)
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])[:24]
}

// ListObservations 列出某批次全部观察。
func (s *Service) ListObservations(batchID int64) ([]model.CoinObservation, error) {
	return s.obs.ListByBatch(batchID)
}

// BatchStoreCount 返回批次总数（供自检）。
func (s *Service) BatchStoreCount() (int, error) {
	return s.batches.Count()
}
