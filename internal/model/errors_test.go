package model

import "testing"

func TestBatchLifecycleTransitions(t *testing.T) {
	if !BatchStatusRecording.CanTransitionTo(BatchStatusPending) {
		t.Fatal("recording should advance to pending")
	}
	if BatchStatusRecording.CanTransitionTo(BatchStatusSealed) {
		t.Fatal("recording must not skip directly to sealed")
	}
	if !BatchStatusPublished.CanTransitionTo(BatchStatusSealed) || !BatchStatusSealed.IsTerminal() {
		t.Fatal("published -> sealed must be the immutable terminal transition")
	}
	if BatchStatusPublished.CanImport() == false || BatchStatusSealed.CanImport() {
		t.Fatal("only sealed batches should reject new evidence")
	}
}

func TestFeatureAndRelationTransitions(t *testing.T) {
	if !FeatureStatusChecking.CanTransitionTo(FeatureStatusValid) {
		t.Fatal("checking feature should be validatable")
	}
	if FeatureStatusExcluded.CanTransitionTo(FeatureStatusValid) {
		t.Fatal("excluded feature must remain immutable")
	}
	if !RelationStatusCandidate.CanTransitionTo(RelationStatusConfirmed) {
		t.Fatal("candidate relation should be confirmable")
	}
	if RelationStatusConfirmed.CanTransitionTo(RelationStatusRejected) {
		t.Fatal("a decided relation must not be silently rewritten")
	}
	if RelationStatusMutual.CanTransitionTo(RelationStatusConfirmed) {
		t.Fatal("a mutual relation must not be promotable to confirmed")
	}
	if !RelationStatusMutual.CanTransitionTo(RelationStatusRejected) {
		t.Fatal("a mutual relation may still be rejected")
	}
	if !RelationStatusMutual.CanTransitionTo(RelationStatusMutual) {
		t.Fatal("a mutual relation may keep accumulating mutual evidence")
	}
}
