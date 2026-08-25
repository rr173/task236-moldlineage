package observation

import (
	"errors"
	"testing"

	"task236-moldlineage/internal/model"
	"task236-moldlineage/internal/store"
)

func TestImportIsIdempotentAndRejectsInvalidMeasurement(t *testing.T) {
	db, err := store.Open(t.TempDir() + "/test.db")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	st := store.NewStores(db)
	svc := NewService(st.Batches, st.Obs)
	b, err := svc.CreateBatch("archive", "test")
	if err != nil {
		t.Fatal(err)
	}
	first, err := svc.ImportObservation(b.ID, "开元通宝", 3.9, 0.1, 24.5, 0.1)
	if err != nil || first.ID == 0 {
		t.Fatalf("first import failed: %v", err)
	}
	if _, err := svc.ImportObservation(b.ID, "开元通宝", 3.9, 0.1, 24.5, 0.1); !errors.Is(err, model.ErrDuplicate) {
		t.Fatalf("expected duplicate error, got %v", err)
	}
	if _, err := svc.ImportObservation(b.ID, "", 3.9, 0.1, 24.5, 0.1); !errors.Is(err, model.ErrInvalid) {
		t.Fatalf("expected invalid denomination, got %v", err)
	}
}

func TestPublishedBatchCanSealButSealedBatchRejectsImport(t *testing.T) {
	db, err := store.Open(t.TempDir() + "/test.db")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	st := store.NewStores(db)
	svc := NewService(st.Batches, st.Obs)
	b, err := svc.CreateBatch("archive", "test")
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.Advance(b.ID); err != nil {
		t.Fatal(err)
	}
	if err := svc.Advance(b.ID); err != nil {
		t.Fatal(err)
	}
	if err := svc.Seal(b.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ImportObservation(b.ID, "开元通宝", 3.9, 0, 24.5, 0); !errors.Is(err, model.ErrLocked) {
		t.Fatalf("expected sealed batch rejection, got %v", err)
	}
}
