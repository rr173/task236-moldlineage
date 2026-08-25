package store

import "database/sql"

// Stores 聚合所有子存储，便于在 HTTP 层与编排层共享。
type Stores struct {
	Batches   *BatchStore
	Obs       *ObservationStore
	Features  *FeatureStore
	Match     *MatchStore
	Relations *RelationStore
	Snapshots *SnapshotStore
}

// NewStores 用同一 *sql.DB 构造全部子存储。
func NewStores(db *sql.DB) *Stores {
	return &Stores{
		Batches:   NewBatchStore(db),
		Obs:       NewObservationStore(db),
		Features:  NewFeatureStore(db),
		Match:     NewMatchStore(db),
		Relations: NewRelationStore(db),
		Snapshots: NewSnapshotStore(db),
	}
}
