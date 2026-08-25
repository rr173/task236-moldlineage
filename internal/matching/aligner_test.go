package matching

import (
	"testing"

	"task236-moldlineage/internal/model"
)

func TestAlignAndStabilityUseMeasurementTolerance(t *testing.T) {
	pairs := [][2]model.CoinFeature{
		{{X: 1, Y: 2, Scale: 1}, {X: 1.1, Y: 2.1, Scale: 1}},
		{{X: 4, Y: 2, Scale: 1}, {X: 4.1, Y: 2.1, Scale: 1}},
	}
	_, residual := Align(pairs)
	if residual <= 0 || !IsStable(residual, 0.1, 0.1) {
		t.Fatalf("expected a small stable residual, got %v", residual)
	}
	if IsStable(residual, 0, 0) {
		t.Fatal("zero measurement tolerance should not accept a nonzero residual")
	}
}

func TestPairFeaturesDoesNotReuseOneTarget(t *testing.T) {
	left := []model.CoinFeature{{ID: 1, Kind: "crack", X: 0, Y: 0, Status: model.FeatureStatusValid}}
	right := []model.CoinFeature{
		{ID: 2, Kind: "crack", X: 0.1, Y: 0, Status: model.FeatureStatusValid},
		{ID: 3, Kind: "crack", X: 4, Y: 0, Status: model.FeatureStatusValid},
	}
	pairs := PairFeatures(left, right, 5)
	if len(pairs) != 1 || pairs[0][1].ID != 2 {
		t.Fatalf("unexpected feature pairing: %+v", pairs)
	}
}
