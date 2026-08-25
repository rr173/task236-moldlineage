package probe

import (
	"errors"
	"testing"

	"task236-moldlineage/internal/lineage"
	"task236-moldlineage/internal/model"
	"task236-moldlineage/internal/observation"
	"task236-moldlineage/internal/store"
)

func TestConfirmedRelationRejectsMutualEvidence(t *testing.T) {
	db, err := store.Open(t.TempDir() + "/relation.db")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	st := store.NewStores(db)
	obs := observation.NewService(st.Batches, st.Obs)
	b, err := obs.CreateBatch("relation", "probe")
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
	svc := lineage.NewService(st.Relations, st.Snapshots, st.Batches)
	if _, err := svc.UpsertRelation(&model.MoldRelation{BatchID: b.ID, ObsA: o1.ID, ObsB: o2.ID, Status: model.RelationStatusCandidate, EvidenceCount: 3}); err != nil {
		t.Fatal(err)
	}
	if err := svc.Confirm(b.ID, o1.ID, o2.ID); err != nil {
		t.Fatal(err)
	}
	if err := svc.MarkMutual(b.ID, o1.ID, o2.ID); !errors.Is(err, model.ErrConflict) {
		t.Fatalf("confirmed relation accepted mutual evidence: %v", err)
	}
	got, err := svc.GetRelation(b.ID, o1.ID, o2.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != model.RelationStatusConfirmed || got.MutualCount != 0 {
		t.Fatalf("confirmed relation was changed: %+v", got)
	}
}
