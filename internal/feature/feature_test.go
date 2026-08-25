package feature

import (
	"errors"
	"testing"

	"task236-moldlineage/internal/model"
	"task236-moldlineage/internal/observation"
	"task236-moldlineage/internal/store"
)

func TestFeatureStatusTransitionIsPersistent(t *testing.T) {
	db, err := store.Open(t.TempDir() + "/test.db")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	st := store.NewStores(db)
	obsSvc := observation.NewService(st.Batches, st.Obs)
	b, err := obsSvc.CreateBatch("features", "test")
	if err != nil {
		t.Fatal(err)
	}
	o, err := obsSvc.ImportObservation(b.ID, "开元通宝", 3.9, 0, 24.5, 0)
	if err != nil {
		t.Fatal(err)
	}
	svc := NewService(st.Features, st.Obs, st.Batches)
	f, err := svc.Add(o.ID, "edge_crack", 2, 3, 0, 1)
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.Validate(f.ID); err != nil {
		t.Fatal(err)
	}
	if err := svc.Validate(f.ID); !errors.Is(err, model.ErrConflict) {
		t.Fatalf("expected invalid repeat transition, got %v", err)
	}
	got, err := svc.Get(f.ID)
	if err != nil || got.Status != model.FeatureStatusValid {
		t.Fatalf("feature status not persisted: %+v, %v", got, err)
	}
}
