package probe

import (
	"errors"
	"testing"

	"task236-moldlineage/internal/lineage"
	"task236-moldlineage/internal/model"
	"task236-moldlineage/internal/observation"
	"task236-moldlineage/internal/store"
)

func TestPublishedSnapshotCannotBeRepublished(t *testing.T) {
	db, err := store.Open(t.TempDir() + "/lineage.db")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	st := store.NewStores(db)
	obs := observation.NewService(st.Batches, st.Obs)
	b, err := obs.CreateBatch("republish", "probe")
	if err != nil {
		t.Fatal(err)
	}
	o1, err := obs.ImportObservation(b.ID, "甲", 3, 0, 24, 0)
	if err != nil {
		t.Fatal(err)
	}
	o2, err := obs.ImportObservation(b.ID, "乙", 3, 0, 24, 0)
	if err != nil {
		t.Fatal(err)
	}
	lineageSvc := lineage.NewService(st.Relations, st.Snapshots, st.Batches)
	if _, err := lineageSvc.UpsertRelation(&model.MoldRelation{BatchID: b.ID, ObsA: o1.ID, ObsB: o2.ID, EvidenceCount: 2, Status: model.RelationStatusCandidate}); err != nil {
		t.Fatal(err)
	}
	if err := lineageSvc.Confirm(b.ID, o1.ID, o2.ID); err != nil {
		t.Fatal(err)
	}
	if err := obs.Advance(b.ID); err != nil {
		t.Fatal(err)
	}
	if err := obs.Advance(b.ID); err != nil {
		t.Fatal(err)
	}
	first, err := lineageSvc.CreateSnapshot(b.ID, "first", nil, 1)
	if err != nil {
		t.Fatal(err)
	}
	if err := lineageSvc.PublishSnapshot(first.ID); err != nil {
		t.Fatal(err)
	}
	second, err := lineageSvc.CreateSnapshot(b.ID, "second", nil, 1)
	if err != nil {
		t.Fatal(err)
	}
	if err := lineageSvc.PublishSnapshot(second.ID); err != nil {
		t.Fatal(err)
	}
	if err := lineageSvc.PublishSnapshot(second.ID); !errors.Is(err, model.ErrLocked) {
		t.Fatalf("republishing a frozen snapshot returned %v", err)
	}
	gotFirst, err := st.Snapshots.Get(first.ID)
	if err != nil {
		t.Fatal(err)
	}
	gotSecond, err := st.Snapshots.Get(second.ID)
	if err != nil {
		t.Fatal(err)
	}
	if gotFirst.Status != model.SnapshotStatusSuperseded || gotSecond.Status != model.SnapshotStatusPublished {
		t.Fatalf("snapshot history changed: first=%s second=%s", gotFirst.Status, gotSecond.Status)
	}
}
