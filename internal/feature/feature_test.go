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

// TestWornFeatureCannotRevertToValid 验证标记为磨损的特征不能再被校验回 valid。
func TestWornFeatureCannotRevertToValid(t *testing.T) {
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
	if err := svc.MarkWorn(f.ID); err != nil {
		t.Fatal(err)
	}
	// worn 不可回退为 valid
	if err := svc.Validate(f.ID); !errors.Is(err, model.ErrConflict) {
		t.Fatalf("worn feature must not revert to valid, got %v", err)
	}
	got, err := svc.Get(f.ID)
	if err != nil || got.Status != model.FeatureStatusWorn {
		t.Fatalf("worn feature should stay worn: %+v, %v", got, err)
	}
	// worn 仍可被进一步排除
	if err := svc.Exclude(f.ID, "corroded"); err != nil {
		t.Fatalf("worn feature should still be excludable, got %v", err)
	}
}
