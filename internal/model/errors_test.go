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
	if FeatureStatusWorn.CanTransitionTo(FeatureStatusValid) {
		t.Fatal("worn feature must not revert to valid")
	}
	if !FeatureStatusWorn.CanTransitionTo(FeatureStatusExcluded) {
		t.Fatal("worn feature should still be excludable")
	}
	if !RelationStatusCandidate.CanTransitionTo(RelationStatusConfirmed) {
		t.Fatal("candidate relation should be confirmable")
	}
	if RelationStatusConfirmed.CanTransitionTo(RelationStatusRejected) {
		t.Fatal("a decided relation must not be silently rewritten")
	}
}
