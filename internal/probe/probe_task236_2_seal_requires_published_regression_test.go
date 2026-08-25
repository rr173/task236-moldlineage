package probe

import (
	"errors"
	"testing"

	"task236-moldlineage/internal/model"
	"task236-moldlineage/internal/observation"
	"task236-moldlineage/internal/store"
)

func TestSealRequiresPublishedBatch(t *testing.T) {
	db, err := store.Open(t.TempDir() + "/batch.db")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	st := store.NewStores(db)
	svc := observation.NewService(st.Batches, st.Obs)
	b, err := svc.CreateBatch("seal", "probe")
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.Seal(b.ID); !errors.Is(err, model.ErrLocked) {
		t.Fatalf("recording batch was sealable: %v", err)
	}
	got, err := svc.GetBatch(b.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != model.BatchStatusRecording {
		t.Fatalf("failed seal changed status to %s", got.Status)
	}
}
