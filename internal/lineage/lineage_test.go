package lineage

import (
	"errors"
	"testing"

	"task236-moldlineage/internal/model"
	"task236-moldlineage/internal/observation"
	"task236-moldlineage/internal/store"
)

func TestConfirmedRelationCanBePublishedIntoSnapshot(t *testing.T) {
	db, err := store.Open(t.TempDir() + "/test.db")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	st := store.NewStores(db)
	obsSvc := observation.NewService(st.Batches, st.Obs)
	b, err := obsSvc.CreateBatch("lineage", "test")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := obsSvc.ImportObservation(b.ID, "甲", 3, 0, 24, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := obsSvc.ImportObservation(b.ID, "乙", 3, 0, 24, 0); err != nil {
		t.Fatal(err)
	}
	rels := store.NewRelationStore(db)
	snaps := store.NewSnapshotStore(db)
	svc := NewService(rels, snaps, st.Batches)
	if _, err := svc.UpsertRelation(&model.MoldRelation{BatchID: b.ID, ObsA: 1, ObsB: 2, EvidenceCount: 2, Status: model.RelationStatusCandidate}); err != nil {
		t.Fatal(err)
	}
	if err := svc.Confirm(b.ID, 1, 2); err != nil {
		t.Fatal(err)
	}
	if err := obsSvc.Advance(b.ID); err != nil {
		t.Fatal(err)
	}
	if err := obsSvc.Advance(b.ID); err != nil {
		t.Fatal(err)
	}
	snap, err := svc.CreateSnapshot(b.ID, "first", nil, 1)
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.PublishSnapshot(snap.ID); err != nil {
		t.Fatal(err)
	}
	if err := svc.PublishSnapshot(snap.ID); !errors.Is(err, model.ErrLocked) {
		t.Fatalf("expected frozen snapshot rejection, got %v", err)
	}
}

// TestMutualRelationCannotBeConfirmed 验证互斥关系不能被确认进入 confirmed，
// 且 evidence_count 与 mutual_count 都被保留。
func TestMutualRelationCannotBeConfirmed(t *testing.T) {
	db, err := store.Open(t.TempDir() + "/test.db")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	st := store.NewStores(db)
	obsSvc := observation.NewService(st.Batches, st.Obs)
	b, err := obsSvc.CreateBatch("mutual-confirm", "test")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := obsSvc.ImportObservation(b.ID, "甲", 3, 0, 24, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := obsSvc.ImportObservation(b.ID, "乙", 3.1, 0, 24, 0); err != nil {
		t.Fatal(err)
	}
	rels := store.NewRelationStore(db)
	snaps := store.NewSnapshotStore(db)
	svc := NewService(rels, snaps, st.Batches)
	if _, err := svc.UpsertRelation(&model.MoldRelation{
		BatchID: b.ID, ObsA: 1, ObsB: 2,
		EvidenceCount: 2, Status: model.RelationStatusCandidate,
	}); err != nil {
		t.Fatal(err)
	}
	if err := svc.MarkMutual(b.ID, 1, 2); err != nil {
		t.Fatal(err)
	}
	r, err := svc.GetRelation(b.ID, 1, 2)
	if err != nil {
		t.Fatal(err)
	}
	if r.Status != model.RelationStatusMutual || r.MutualCount != 1 || r.EvidenceCount != 2 {
		t.Fatalf("mutual relation should preserve counts: status=%s evidence=%d mutual=%d", r.Status, r.EvidenceCount, r.MutualCount)
	}
	if err := svc.Confirm(b.ID, 1, 2); !errors.Is(err, model.ErrConflict) {
		t.Fatalf("confirming a mutual relation must be rejected with ErrConflict, got %v", err)
	}
	r2, err := svc.GetRelation(b.ID, 1, 2)
	if err != nil {
		t.Fatal(err)
	}
	if r2.Status == model.RelationStatusConfirmed {
		t.Fatal("mutual relation must not enter confirmed")
	}
	if r2.Status != model.RelationStatusMutual || r2.MutualCount != 1 || r2.EvidenceCount != 2 {
		t.Fatalf("counts must be preserved after rejected confirm: status=%s evidence=%d mutual=%d", r2.Status, r2.EvidenceCount, r2.MutualCount)
	}
}
