// Package matching 提供误差感知的局部铸造痕迹对齐与 2D 相似变换稳定性评估。
//
// 核心问题：两枚钱币的局部缺陷（边缘裂口、砂眼等）是否由同一模具铸造。
// 通过对齐两枚钱币的对应痕迹坐标，估计一个旋转+各向等比缩放+平移的相似变换，
// 并以对齐残差是否落在测量误差允许范围内来判定该对应是否"稳定"。
package matching

import (
	"math"
	"sort"

	"task236-moldlineage/internal/model"
)

// Align 估计将特征 fa 对齐到 fb 的最优相似变换，并计算残差。
//
// 采用闭式相似变换（Umeyama 算法简化版，处理 2D 单点对：
// 直接由平移使质心重合、缩放由距离比给出、旋转由方向角差给出）。
// 当特征对为空时返回零变换与 math.MaxFloat64 残差。
func Align(pairs [][2]model.CoinFeature) (model.Transformation, float64) {
	if len(pairs) == 0 {
		return model.Transformation{}, math.MaxFloat64
	}
	// 聚合两组质心与尺度。
	var sxA, syA, sxB, syB, sumA, sumB float64
	for _, p := range pairs {
		a, b := p[0], p[1]
		sxA += a.X
		syA += a.Y
		sxB += b.X
		syB += b.Y
		sumA += a.Scale
		sumB += b.Scale
	}
	n := float64(len(pairs))
	cxA, cyA := sxA/n, syA/n
	cxB, cyB := sxB/n, syB/n
	sa, sb := sumA/n, sumB/n

	// 旋转：取第一对相对方向角差；缩放：目标/源平均尺度比。
	rot := 0.0
	if len(pairs) > 0 {
		da := math.Atan2(pairs[0][0].Y-cyA, pairs[0][0].X-cxA)
		db := math.Atan2(pairs[0][1].Y-cyB, pairs[0][1].X-cxB)
		rot = db - da
	}
	scale := 1.0
	if sa > 1e-9 {
		scale = sb / sa
	}
	// 平移：使旋转+缩放后的 A 质心与 B 质心重合。
	tx := cxB - (scale*math.Cos(rot)*cxA - scale*math.Sin(rot)*cyA)
	ty := cyB - (scale*math.Sin(rot)*cxA + scale*math.Cos(rot)*cyA)

	t := model.Transformation{Rotation: rot, Scale: scale, Tx: tx, Ty: ty}

	// 残差：变换后 A 坐标与 B 坐标的均方根距离。
	var sq float64
	for _, p := range pairs {
		px, py := apply(t, p[0].X, p[0].Y)
		d := math.Hypot(px-p[1].X, py-p[1].Y)
		sq += d * d
	}
	residual := math.Sqrt(sq / n)
	return t, residual
}

// IsStable 判定对齐是否稳定：残差须小于两枚钱币测量误差的合并阈值。
func IsStable(residual, errATol, errBTol float64) bool {
	if math.IsInf(residual, 1) {
		return false
	}
	threshold := 2.0 * (errATol + errBTol) // 误差联合允许带
	return residual <= threshold && residual >= 0
}

// StabilityScore 将稳定性映射为 0..1 的置信分：残差越小越接近 1。
func StabilityScore(residual, errATol, errBTol float64) float64 {
	threshold := 2.0 * (errATol + errBTol)
	if threshold <= 0 {
		return 0
	}
	s := 1.0 - residual/threshold
	if s < 0 {
		return 0
	}
	if s > 1 {
		return 1
	}
	return s
}

// PairFeatures 将两枚钱币的有效特征按"同类 + 就近"配对，返回候选对应对。
// 仅配对 kind 相同且空间距离在 maxDist 内的特征。
func PairFeatures(fa, fb []model.CoinFeature, maxDist float64) [][2]model.CoinFeature {
	var aValid, bValid []model.CoinFeature
	for _, f := range fa {
		if f.Status == model.FeatureStatusValid || f.Status == model.FeatureStatusWorn {
			aValid = append(aValid, f)
		}
	}
	for _, f := range fb {
		if f.Status == model.FeatureStatusValid || f.Status == model.FeatureStatusWorn {
			bValid = append(bValid, f)
		}
	}
	var pairs [][2]model.CoinFeature
	used := make(map[int64]struct{}, len(bValid))
	for _, a := range aValid {
		best := -1
		bestD := math.MaxFloat64
		for i, b := range bValid {
			if _, exists := used[b.ID]; exists {
				continue
			}
			if a.Kind != b.Kind {
				continue
			}
			d := math.Hypot(a.X-b.X, a.Y-b.Y)
			if d < bestD {
				bestD = d
				best = i
			}
		}
		if best >= 0 && bestD <= maxDist {
			pairs = append(pairs, [2]model.CoinFeature{a, bValid[best]})
			used[bValid[best].ID] = struct{}{}
		}
	}
	return pairs
}

// IsOneToOne verifies that an inference result does not reuse either side of a feature pair.
func IsOneToOne(pairs [][2]model.CoinFeature) bool {
	left := make(map[int64]struct{}, len(pairs))
	right := make(map[int64]struct{}, len(pairs))
	for _, pair := range pairs {
		if pair[0].ID == 0 || pair[1].ID == 0 {
			return false
		}
		if _, exists := left[pair[0].ID]; exists {
			return false
		}
		if _, exists := right[pair[1].ID]; exists {
			return false
		}
		left[pair[0].ID] = struct{}{}
		right[pair[1].ID] = struct{}{}
	}
	return true
}

// RankByResidual 按残差升序排序匹配结果（稳定优先）。
func RankByResidual(ms []model.MatchResult) []model.MatchResult {
	out := make([]model.MatchResult, len(ms))
	copy(out, ms)
	sort.SliceStable(out, func(i, j int) bool {
		return out[i].Residual < out[j].Residual
	})
	return out
}

func apply(t model.Transformation, x, y float64) (float64, float64) {
	// p' = s*R*p + t
	rx := t.Scale * (math.Cos(t.Rotation)*x - math.Sin(t.Rotation)*y)
	ry := t.Scale * (math.Sin(t.Rotation)*x + math.Cos(t.Rotation)*y)
	return rx + t.Tx, ry + t.Ty
}
