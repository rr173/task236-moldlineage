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

// TestRejectedRelationCannotBeConfirmed 回归：已否决的关系不得再次确认，
// 且 Confirm 必须返回冲突错误而非静默成功。
func TestRejectedRelationCannotBeConfirmed(t *testing.T) {
	db, err := store.Open(t.TempDir() + "/test.db")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	st := store.NewStores(db)
	obsSvc := observation.NewService(st.Batches, st.Obs)
	b, err := obsSvc.CreateBatch("reject", "test")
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
	if _, err := svc.UpsertRelation(&model.MoldRelation{
		BatchID: b.ID, ObsA: 1, ObsB: 2,
		EvidenceCount: 2, Status: model.RelationStatusCandidate,
	}); err != nil {
		t.Fatal(err)
	}
	if err := svc.Reject(b.ID, 1, 2); err != nil {
		t.Fatalf("reject: %v", err)
	}
	// 研究者明确排除后，再次确认必须失败并保留 rejected。
	if err := svc.Confirm(b.ID, 1, 2); !errors.Is(err, model.ErrConflict) {
		t.Fatalf("expected ErrConflict re-confirming a rejected relation, got %v", err)
	}
	r, err := svc.GetRelation(b.ID, 1, 2)
	if err != nil {
		t.Fatal(err)
	}
	if r.Status != model.RelationStatusRejected {
		t.Fatalf("rejected relation must stay rejected, got %s", r.Status)
	}
}

// TestRejectedRelationSurvivesReInfer 回归：重新推断不得把 rejected 关系改回 candidate，
// 否则随后的 Confirm 会让被排除的关系重新进入 confirmed。
func TestRejectedRelationSurvivesReInfer(t *testing.T) {
	db, err := store.Open(t.TempDir() + "/test.db")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	st := store.NewStores(db)
	obsSvc := observation.NewService(st.Batches, st.Obs)
	b, err := obsSvc.CreateBatch("reinfer", "test")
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
	if _, err := svc.UpsertRelation(&model.MoldRelation{
		BatchID: b.ID, ObsA: 1, ObsB: 2,
		EvidenceCount: 2, Status: model.RelationStatusCandidate,
	}); err != nil {
		t.Fatal(err)
	}
	if err := svc.Reject(b.ID, 1, 2); err != nil {
		t.Fatalf("reject: %v", err)
	}
	// 重新推断（研究者再次提交推断请求）不得覆盖已做出的否决。
	if _, err := svc.UpsertRelation(&model.MoldRelation{
		BatchID: b.ID, ObsA: 1, ObsB: 2,
		EvidenceCount: 2, Status: model.RelationStatusCandidate,
	}); err != nil {
		t.Fatal(err)
	}
	r, err := svc.GetRelation(b.ID, 1, 2)
	if err != nil {
		t.Fatal(err)
	}
	if r.Status != model.RelationStatusRejected {
		t.Fatalf("re-infer must not overwrite rejected, got %s", r.Status)
	}
	// 即便证据足够，已否决的关系也不能被确认。
	if err := svc.Confirm(b.ID, 1, 2); !errors.Is(err, model.ErrConflict) {
		t.Fatalf("expected ErrConflict after re-infer on rejected relation, got %v", err)
	}
	if r, _ := svc.GetRelation(b.ID, 1, 2); r.Status != model.RelationStatusRejected {
		t.Fatalf("rejected relation must remain rejected, got %s", r.Status)
	}
}
