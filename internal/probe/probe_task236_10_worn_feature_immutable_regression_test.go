package probe

import (
	"errors"
	"testing"

	"task236-moldlineage/internal/feature"
	"task236-moldlineage/internal/model"
	"task236-moldlineage/internal/observation"
	"task236-moldlineage/internal/store"
)

func TestWornFeatureCannotReturnToValid(t *testing.T) {
	db, err := store.Open(t.TempDir() + "/feature.db")
	if err != nil { t.Fatal(err) }
	defer db.Close()
	st := store.NewStores(db)
	obs := observation.NewService(st.Batches, st.Obs)
	b, err := obs.CreateBatch("worn", "probe")
	if err != nil { t.Fatal(err) }
	o, err := obs.ImportObservation(b.ID, "甲", 3, 0, 24, 0)
	if err != nil { t.Fatal(err) }
	svc := feature.NewService(st.Features, st.Obs, st.Batches)
	f, err := svc.Add(o.ID, "edge_crack", 2, 3, 0, 1)
	if err != nil { t.Fatal(err) }
	if err := svc.MarkWorn(f.ID); err != nil { t.Fatal(err) }
	if err := svc.Validate(f.ID); !errors.Is(err, model.ErrConflict) { t.Fatalf("worn feature was revalidated: %v", err) }
	got, err := svc.Get(f.ID)
	if err != nil { t.Fatal(err) }
	if got.Status != model.FeatureStatusWorn { t.Fatalf("feature status changed to %s", got.Status) }
}
