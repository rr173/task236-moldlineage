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
