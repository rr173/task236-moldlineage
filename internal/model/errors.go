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
	BatchStatusPublished BatchStatus = "published"  // 已发布
	BatchStatusSealed    BatchStatus = "sealed"     // 封存
)

// IsTerminal 批次是否处于不可变终态。
func (s BatchStatus) IsTerminal() bool {
	return s == BatchStatusPublished || s == BatchStatusSealed
}

// FeatureStatus 钱币特征状态。
type FeatureStatus string

const (
	FeatureStatusChecking  FeatureStatus = "checking" // 待校验
	FeatureStatusValid     FeatureStatus = "valid"    // 有效
	FeatureStatusWorn      FeatureStatus = "worn"     // 磨损
	FeatureStatusExcluded  FeatureStatus = "excluded" // 排除
)

// RelationStatus 模具关系状态。
type RelationStatus string

const (
	RelationStatusCandidate RelationStatus = "candidate" // 候选
	RelationStatusMutual    RelationStatus = "mutual"    // 互斥
	RelationStatusConfirmed RelationStatus = "confirmed" // 确认
	RelationStatusRejected  RelationStatus = "rejected"  // 否决
)

// SnapshotStatus 谱系快照状态。
type SnapshotStatus string

const (
	SnapshotStatusDraft     SnapshotStatus = "draft"     // 草稿
	SnapshotStatusPublished SnapshotStatus = "published" // 发布
	SnapshotStatusSuperseded SnapshotStatus = "superseded" // 替代
)
