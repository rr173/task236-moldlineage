// Package feature 封装钱币局部铸造痕迹特征的录入与校验（有效/磨损/排除）。
package feature

import (
	"fmt"
	"strings"

	"task236-moldlineage/internal/model"
	"task236-moldlineage/internal/store"
)

// Service 特征服务。
type Service struct {
	features *store.FeatureStore
	obs      *store.ObservationStore
	batches  *store.BatchStore
}

// NewService 构造特征服务。
func NewService(features *store.FeatureStore, obs *store.ObservationStore, batches *store.BatchStore) *Service {
	return &Service{features: features, obs: obs, batches: batches}
}

// Add 为某观察添加一个局部痕迹特征。
func (s *Service) Add(observationID int64, kind string, x, y, angle, scale float64) (*model.CoinFeature, error) {
	o, err := s.obs.Get(observationID)
	if err != nil {
		return nil, err
	}
	b, err := s.batches.Get(o.BatchID)
	if err != nil {
		return nil, err
	}
	if !b.Status.CanImport() {
		return nil, fmt.Errorf("%w: batch %d is sealed", model.ErrLocked, b.ID)
	}
	kind = strings.TrimSpace(kind)
	if kind == "" {
		return nil, fmt.Errorf("%w: feature kind required", model.ErrInvalid)
	}
	if scale <= 0 || scale > o.Diameter || x < -o.Diameter || x > o.Diameter || y < -o.Diameter || y > o.Diameter {
		return nil, fmt.Errorf("%w: feature scale must be positive", model.ErrInvalid)
	}
	f := &model.CoinFeature{
		ObservationID: observationID,
		Kind:          kind,
		X:             x, Y: y, Angle: angle, Scale: scale,
		Status: model.FeatureStatusChecking,
	}
	return s.features.Create(f)
}

// Validate 将特征校验为有效。
func (s *Service) Validate(id int64) error {
	return s.transition(id, model.FeatureStatusValid, "")
}

// MarkWorn 标记特征为磨损（仍可用于对齐，但权重降低）。
func (s *Service) MarkWorn(id int64) error {
	return s.transition(id, model.FeatureStatusWorn, "worn by circulation")
}

// Exclude 排除特征（如腐蚀伪迹），须给出理由。
func (s *Service) Exclude(id int64, reason string) error {
	reason = strings.TrimSpace(reason)
	if reason == "" {
		return fmt.Errorf("%w: exclusion reason required", model.ErrInvalid)
	}
	return s.transition(id, model.FeatureStatusExcluded, reason)
}

// Get 获取特征。
func (s *Service) Get(id int64) (*model.CoinFeature, error) {
	return s.features.Get(id)
}

// ListByObservation 列出某观察全部特征。
func (s *Service) ListByObservation(observationID int64) ([]model.CoinFeature, error) {
	return s.features.ListByObservation(observationID)
}

func (s *Service) transition(id int64, next model.FeatureStatus, reason string) error {
	f, err := s.features.Get(id)
	if err != nil {
		return err
	}
	obs, err := s.obs.Get(f.ObservationID)
	if err != nil {
		return err
	}
	b, err := s.batches.Get(obs.BatchID)
	if err != nil {
		return err
	}
	if !b.Status.CanImport() {
		return fmt.Errorf("%w: batch %d is sealed", model.ErrLocked, b.ID)
	}
	if f.Status != model.FeatureStatusExcluded && !f.Status.CanTransitionTo(next) {
		return fmt.Errorf("%w: feature %d cannot move from %s to %s", model.ErrConflict, id, f.Status, next)
	}
	return s.features.SetStatus(id, next, reason)
}
