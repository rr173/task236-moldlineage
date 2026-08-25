package lineage

import (
	"errors"
	"testing"
	"time"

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

// TestRepublishingPublishedSnapshotIsRejectedPreservesHistory 验证：
// 已发布快照在新版本发布后不能被再次发布，且同批次旧版本进入 superseded
// 时仍保留其原始 published_at（发布历史不被覆盖）。
func TestRepublishingPublishedSnapshotIsRejectedPreservesHistory(t *testing.T) {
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
	// 发布第一个快照。
	first, err := svc.CreateSnapshot(b.ID, "v1", nil, 1)
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.PublishSnapshot(first.ID); err != nil {
		t.Fatal(err)
	}
	firstPub, err := snaps.Get(first.ID)
	if err != nil {
		t.Fatal(err)
	}
	if firstPub.Status != model.SnapshotStatusPublished || firstPub.PublishedAt == nil {
		t.Fatalf("first snapshot should be published with a timestamp, got %+v", firstPub)
	}
	originalPublishedAt := *firstPub.PublishedAt

	// 已发布的 first 不能再次发布（避免覆盖其发布历史）。
	if err := svc.PublishSnapshot(first.ID); !errors.Is(err, model.ErrLocked) {
		t.Fatalf("expected republish rejection, got %v", err)
	}
	// 直接走存储层也应被拒绝，防止绕过服务编排。
	if err := snaps.Publish(first.ID); !errors.Is(err, model.ErrLocked) {
		t.Fatalf("expected store republish rejection, got %v", err)
	}

	// 发布同批次第二个快照，first 应进入 superseded，published_at 保持原值不变。
	time.Sleep(time.Millisecond) // 确保 now 推进，便于区分新旧时间戳
	second, err := svc.CreateSnapshot(b.ID, "v2", nil, 1)
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.PublishSnapshot(second.ID); err != nil {
		t.Fatal(err)
	}
	superseded, err := snaps.Get(first.ID)
	if err != nil {
		t.Fatal(err)
	}
	if superseded.Status != model.SnapshotStatusSuperseded {
		t.Fatalf("first snapshot should be superseded after v2 publish, got %s", superseded.Status)
	}
	if superseded.PublishedAt == nil || !superseded.PublishedAt.Equal(originalPublishedAt) {
		t.Fatalf("superseded snapshot must retain its original published_at %v, got %v",
			originalPublishedAt, superseded.PublishedAt)
	}
	// superseded 为终态，不可再次发布。
	if err := svc.PublishSnapshot(first.ID); !errors.Is(err, model.ErrLocked) {
		t.Fatalf("expected superseded republish rejection, got %v", err)
	}
}
