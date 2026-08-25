package probe

import (
	"errors"
	"testing"

	"task236-moldlineage/internal/lineage"
	"task236-moldlineage/internal/model"
	"task236-moldlineage/internal/observation"
	"task236-moldlineage/internal/store"
)

func TestSnapshotParentMustBelongToBatch(t *testing.T) {
	db, err := store.Open(t.TempDir() + "/snapshot.db")
	if err != nil { t.Fatal(err) }
	defer db.Close()
	st := store.NewStores(db)
	obs := observation.NewService(st.Batches, st.Obs)
	b1, err := obs.CreateBatch("one", "probe")
	if err != nil { t.Fatal(err) }
	b2, err := obs.CreateBatch("two", "probe")
	if err != nil { t.Fatal(err) }
	for _, id := range []int64{b1.ID, b2.ID} {
		if err := obs.Advance(id); err != nil { t.Fatal(err) }
		if err := obs.Advance(id); err != nil { t.Fatal(err) }
	}
	svc := lineage.NewService(st.Relations, st.Snapshots, st.Batches)
	parent, err := svc.CreateSnapshot(b1.ID, "parent", nil, 0)
	if err != nil { t.Fatal(err) }
	if _, err := svc.CreateSnapshot(b2.ID, "wrong-parent", &parent.ID, 0); !errors.Is(err, model.ErrConflict) {
		t.Fatalf("cross-batch parent was accepted: %v", err)
	}
}
