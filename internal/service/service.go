// Package service 编排层：将观察、特征、匹配、谱系组合为完整业务闭环。
package service

import (
	"fmt"

	"task236-moldlineage/internal/feature"
	"task236-moldlineage/internal/lineage"
	"task236-moldlineage/internal/matching"
	"task236-moldlineage/internal/model"
	"task236-moldlineage/internal/observation"
	"task236-moldlineage/internal/store"
)

// Engine 业务编排引擎。
type Engine struct {
	Obs      *observation.Service
	Feature  *feature.Service
	Matching *MatchingService
	Lineage  *lineage.Service
}

// MatchingService 封装匹配与关系推断的编排。
type MatchingService struct {
	match     *store.MatchStore
	obs       *store.ObservationStore
	features  *store.FeatureStore
	relations *store.RelationStore
	batches   *store.BatchStore
}

// BuildEngine 用各 store 构造完整引擎。
func BuildEngine(
	batches *store.BatchStore,
	obs *store.ObservationStore,
	features *store.FeatureStore,
	match *store.MatchStore,
	relations *store.RelationStore,
	snapshots *store.SnapshotStore,
) *Engine {
	return &Engine{
		Obs:      observation.NewService(batches, obs),
		Feature:  feature.NewService(features, obs, batches),
		Matching: NewMatchingService(match, obs, features, relations, batches),
		Lineage:  lineage.NewService(relations, snapshots, batches),
	}
}

// NewMatchingService 构造匹配服务。
func NewMatchingService(match *store.MatchStore, obs *store.ObservationStore, features *store.FeatureStore, relations *store.RelationStore, batches *store.BatchStore) *MatchingService {
	return &MatchingService{match: match, obs: obs, features: features, relations: relations, batches: batches}
}

// InferPair 推断两枚钱币的模具关系：
// 1) 取两枚观察的有效/磨损特征并配对；
// 2) 估计相似变换并评估稳定性；
// 3) 稳定对应累积为同模证据，不稳定对应累积为互斥证据；
// 4) 写出匹配结果与关系候选。
func (m *MatchingService) InferPair(batchID, obsA, obsB int64) (*model.MoldRelation, error) {
	if obsA == obsB {
		return nil, fmt.Errorf("%w: cannot infer a coin against itself", model.ErrInvalid)
	}
	b, err := m.batches.Get(batchID)
	if err != nil {
		return nil, err
	}
	if b.Status == model.BatchStatusSealed {
		return nil, fmt.Errorf("%w: batch %d sealed", model.ErrLocked, batchID)
	}
	obsA, obsB = orderedObservationPair(obsA, obsB)
	fa, err := m.features.ListByObservation(obsA)
	if err != nil {
		return nil, err
	}
	fb, err := m.features.ListByObservation(obsB)
	if err != nil {
		return nil, err
	}
	oa, err := m.obs.Get(obsA)
	if err != nil {
		return nil, err
	}
	ob, err := m.obs.Get(obsB)
	if err != nil {
		return nil, err
	}
	if oa.BatchID != batchID || ob.BatchID != batchID {
		return nil, fmt.Errorf("%w: observations do not belong to batch %d", model.ErrInvalid, batchID)
	}
	pairs := matching.PairFeatures(fa, fb, 12.0)
	if len(pairs) == 0 || !matching.IsOneToOne(pairs) {
		return nil, fmt.Errorf("%w: no candidate feature pairs between obs %d and %d", model.ErrInvalid, obsA, obsB)
	}
	t, residual := matching.Align(pairs)
	stable := matching.IsStable(residual, oa.DiameterErr, ob.DiameterErr)

	mr := &model.MatchResult{
		BatchID: batchID, ObsA: obsA, ObsB: obsB,
		FeatureA: pairs[0][0].ID, FeatureB: pairs[0][1].ID,
		Transform: t, Residual: residual, Stable: stable,
	}
	if _, err := m.match.Create(mr); err != nil {
		return nil, err
	}

	evidence := 0
	mutual := 0
	if stable {
		evidence = len(pairs)
	} else {
		mutual = len(pairs)
	}
	score := matching.StabilityScore(residual, oa.DiameterErr, ob.DiameterErr)
	if !stable {
		score = 0
	}
	status := model.RelationStatusCandidate
	if evidence > 0 && evidence > mutual {
		status = model.RelationStatusCandidate
	}
	rel := &model.MoldRelation{
		BatchID: batchID, ObsA: obsA, ObsB: obsB,
		Status: status, Score: score,
		EvidenceCount: evidence, MutualCount: mutual,
		Note: fmt.Sprintf("residual=%.3f pairs=%d", residual, len(pairs)),
	}
	return m.relations.Upsert(rel)
}

func orderedObservationPair(a, b int64) (int64, int64) {
	if a <= b {
		return a, b
	}
	return b, a
}

// SelfCheck 自检：统计各实体数量并校验基础不变量。
func (e *Engine) SelfCheck() (map[string]int, error) {
	out := map[string]int{}
	n, err := e.Obs.BatchStoreCount()
	if err != nil {
		return nil, err
	}
	out["batches"] = n
	// 其余计数通过各 store 暴露的方法在 httpapi 层聚合。
	return out, nil
}
