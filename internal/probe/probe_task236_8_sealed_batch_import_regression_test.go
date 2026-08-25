package probe

import (
	"errors"
	"testing"

	"task236-moldlineage/internal/model"
	"task236-moldlineage/internal/observation"
	"task236-moldlineage/internal/store"
)

func TestSealedBatchRejectsNewObservation(t *testing.T) {
	db, err := store.Open(t.TempDir() + "/batch.db")
	if err != nil { t.Fatal(err) }
	defer db.Close()
	st := store.NewStores(db)
	svc := observation.NewService(st.Batches, st.Obs)
	b, err := svc.CreateBatch("sealed", "probe")
	if err != nil { t.Fatal(err) }
	if err := svc.Advance(b.ID); err != nil { t.Fatal(err) }
	if err := svc.Advance(b.ID); err != nil { t.Fatal(err) }
	if err := svc.Seal(b.ID); err != nil { t.Fatal(err) }
	if _, err := svc.ImportObservation(b.ID, "甲", 3, 0, 24, 0); !errors.Is(err, model.ErrLocked) {
		t.Fatalf("sealed batch accepted an observation: %v", err)
	}
}
