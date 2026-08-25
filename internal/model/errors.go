// Package model 定义古钱币铸造模具谱系推断服务的领域实体、状态枚举与错误。
package model

import "errors"

// 通用领域错误。
var (
	// ErrNotFound 资源不存在。
	ErrNotFound = errors.New("resource not found")
	// ErrConflict 状态冲突或唯一键冲突。
	ErrConflict = errors.New("state conflict")
	// ErrInvalid 输入非法或自相矛盾。
	ErrInvalid = errors.New("invalid input")
	// ErrLocked 目标已被封存/替代，禁止修改。
	ErrLocked = errors.New("target is sealed or superseded")
	// ErrDuplicate 重复观察指纹，幂等拒绝。
	ErrDuplicate = errors.New("duplicate observation fingerprint")
)

// BatchStatus 观察批次状态。
type BatchStatus string

const (
	BatchStatusRecording BatchStatus = "recording" // 录入中
	BatchStatusPending   BatchStatus = "pending"   // 待推断
	BatchStatusPublished BatchStatus = "published" // 已发布
	BatchStatusSealed    BatchStatus = "sealed"    // 封存
)

// IsTerminal 批次是否处于不可变终态。
func (s BatchStatus) IsTerminal() bool {
	return s == BatchStatusSealed
}

// CanImport 表示批次是否仍允许追加观察、特征和比较证据。
func (s BatchStatus) CanImport() bool {
	return s == BatchStatusRecording || s == BatchStatusPending || s == BatchStatusPublished
}

// CanTransitionTo 判断批次状态是否能沿业务生命周期前进。
func (s BatchStatus) CanTransitionTo(next BatchStatus) bool {
	switch s {
	case BatchStatusRecording:
		return next == BatchStatusPending
	case BatchStatusPending:
		return next == BatchStatusPublished
	case BatchStatusPublished:
		return next == BatchStatusSealed
	default:
		return false
	}
}

// FeatureStatus 钱币特征状态。
type FeatureStatus string

const (
	FeatureStatusChecking FeatureStatus = "checking" // 待校验
	FeatureStatusValid    FeatureStatus = "valid"    // 有效
	FeatureStatusWorn     FeatureStatus = "worn"     // 磨损
	FeatureStatusExcluded FeatureStatus = "excluded" // 排除
)

// CanTransitionTo 判断痕迹特征能否进入目标状态。
func (s FeatureStatus) CanTransitionTo(next FeatureStatus) bool {
	switch s {
	case FeatureStatusChecking:
		return next == FeatureStatusValid || next == FeatureStatusWorn || next == FeatureStatusExcluded
	case FeatureStatusValid:
		return next == FeatureStatusWorn || next == FeatureStatusExcluded
	case FeatureStatusWorn:
		return next == FeatureStatusExcluded
	default:
		return false
	}
}

// RelationStatus 模具关系状态。
type RelationStatus string

const (
	RelationStatusCandidate RelationStatus = "candidate" // 候选
	RelationStatusMutual    RelationStatus = "mutual"    // 互斥
	RelationStatusConfirmed RelationStatus = "confirmed" // 确认
	RelationStatusRejected  RelationStatus = "rejected"  // 否决
)

// IsDecision 表示关系是否已经被研究者裁决。
func (s RelationStatus) IsDecision() bool {
	return s == RelationStatusConfirmed || s == RelationStatusRejected || s == RelationStatusMutual
}

// CanTransitionTo 判断关系是否允许进入目标裁决状态。
func (s RelationStatus) CanTransitionTo(next RelationStatus) bool {
	if s == next {
		return s == RelationStatusCandidate || s == RelationStatusMutual
	}
	return s == RelationStatusCandidate && (next == RelationStatusConfirmed || next == RelationStatusRejected || next == RelationStatusMutual)
}

// CanAccumulateMutual 表示关系是否还能接收互斥证据事件。
func (s RelationStatus) CanAccumulateMutual() bool {
	return s == RelationStatusCandidate || s == RelationStatusMutual
}

// SnapshotStatus 谱系快照状态。
type SnapshotStatus string

const (
	SnapshotStatusDraft      SnapshotStatus = "draft"      // 草稿
	SnapshotStatusPublished  SnapshotStatus = "published"  // 发布
	SnapshotStatusSuperseded SnapshotStatus = "superseded" // 替代
)

// IsFrozen 表示快照内容已不能再被覆盖：一旦发布（published）或被替代（superseded），
// 其 published_at 与关系快照即冻结，禁止再次发布以保留同批次的发布历史。
func (s SnapshotStatus) IsFrozen() bool {
	return s == SnapshotStatusPublished || s == SnapshotStatusSuperseded
}

// CanBeParent 表示快照是否还能作为新的草稿快照的父版本。
func (s SnapshotStatus) CanBeParent() bool {
	return s == SnapshotStatusDraft
}

// CanTransitionTo 判断快照状态能否沿发布生命周期前进。
// 发布是单向的：只有草稿可发布；已发布可被替代为 superseded；superseded 为终态。
func (s SnapshotStatus) CanTransitionTo(next SnapshotStatus) bool {
	switch s {
	case SnapshotStatusDraft:
		return next == SnapshotStatusPublished
	case SnapshotStatusPublished:
		return next == SnapshotStatusSuperseded
	default:
		return false
	}
}
