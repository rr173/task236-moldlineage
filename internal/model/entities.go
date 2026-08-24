package model

import "time"

// ObservationBatch 钱币观察批次：一批钱币图像与测量录入的容器。
type ObservationBatch struct {
	ID          int64       `json:"id"`
	Name        string      `json:"name"`
	Status      BatchStatus `json:"status"`
	Source      string      `json:"source"`       // 来源描述
	CreatedAt   time.Time   `json:"created_at"`
	PublishedAt *time.Time  `json:"published_at,omitempty"`
	SealedAt    *time.Time  `json:"sealed_at,omitempty"`
}

// CoinObservation 单枚钱币观察：轮廓、重量与误差信息。
type CoinObservation struct {
	ID           int64     `json:"id"`
	BatchID      int64     `json:"batch_id"`
	Fingerprint  string    `json:"fingerprint"`  // 观察指纹，幂等键
	Denomination string    `json:"denomination"` // 钱文/面值
	Weight       float64   `json:"weight"`       // 称重(g)
	WeightErr    float64   `json:"weight_err"`   // 称重误差
	Diameter     float64   `json:"diameter"`     // 直径(mm)
	DiameterErr  float64   `json:"diameter_err"` // 直径误差
	CreatedAt    time.Time `json:"created_at"`
}

// CoinFeature 钱币局部痕迹特征（铸造缺陷/边缘刻痕）。
type CoinFeature struct {
	ID          int64          `json:"id"`
	ObservationID int64        `json:"observation_id"`
	Kind        string         `json:"kind"`        // 缺陷类型：edge_crack/pitting/flash 等
	X           float64        `json:"x"`           // 局部坐标
	Y           float64        `json:"y"`
	Angle       float64        `json:"angle"`       // 相对于轮廓基准角
	Scale       float64        `json:"scale"`       // 特征尺度
	Status      FeatureStatus  `json:"status"`
	Reason      string         `json:"reason,omitempty"` // 校验/排除理由
	CreatedAt   time.Time      `json:"created_at"`
}

// Transformation 2D 相似变换：旋转+平移+各向等比缩放，用于痕迹对齐。
type Transformation struct {
	Rotation float64 `json:"rotation"` // 弧度
	Scale    float64 `json:"scale"`
	Tx       float64 `json:"tx"`
	Ty       float64 `json:"ty"`
}

// MatchResult 两枚钱币在某一对应特征对上的对齐结果。
type MatchResult struct {
	ID              int64         `json:"id"`
	BatchID         int64         `json:"batch_id"`
	ObsA            int64         `json:"obs_a"`
	ObsB            int64         `json:"obs_b"`
	FeatureA        int64         `json:"feature_a"`
	FeatureB        int64         `json:"feature_b"`
	Transform       Transformation `json:"transform"`
	Residual        float64       `json:"residual"`     // 对齐残差
	Stable          bool          `json:"stable"`       // 是否通过稳定性阈值
	CreatedAt       time.Time     `json:"created_at"`
}

// MoldRelation 共享模具候选关系（一对钱币）。
type MoldRelation struct {
	ID          int64          `json:"id"`
	BatchID     int64          `json:"batch_id"`
	ObsA        int64          `json:"obs_a"`
	ObsB        int64          `json:"obs_b"`
	Status      RelationStatus `json:"status"`
	Score       float64        `json:"score"`       // 同模置信分
	EvidenceCount int          `json:"evidence_count"` // 支持证据数
	MutualCount int            `json:"mutual_count"`   // 互斥证据数
	Note        string         `json:"note,omitempty"`
	UpdatedAt   time.Time      `json:"updated_at"`
}

// LineageSnapshot 谱系快照：冻结某一时刻的模具关系证据权重。
type LineageSnapshot struct {
	ID          int64          `json:"id"`
	BatchID     int64          `json:"batch_id"`
	Name        string         `json:"name"`
	Status      SnapshotStatus `json:"status"`
	ParentID    *int64         `json:"parent_id,omitempty"`
	RelationCount int          `json:"relation_count"`
	CreatedAt   time.Time      `json:"created_at"`
	PublishedAt *time.Time     `json:"published_at,omitempty"`
}
