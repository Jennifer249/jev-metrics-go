package jevmetrics

import (
	"math"
	"testing"
)

func TestBrierScore(t *testing.T) {
	got := BrierScore([]float64{0.9, 0.1, 0.8, 0.2}, []int{1, 0, 1, 0})
	if math.Abs(got-0.025) > 1e-9 {
		t.Fatalf("expected 0.025, got %v", got)
	}
}

func TestPrecisionRecall(t *testing.T) {
	p, r := PrecisionRecall([]float64{0.9, 0.7, 0.4, 0.2}, []int{1, 0, 1, 0}, 0.5)
	if math.Abs(p-0.5) > 1e-9 || math.Abs(r-0.5) > 1e-9 {
		t.Fatalf("expected (0.5, 0.5), got (%v, %v)", p, r)
	}
}

func TestEstimateTokenCost(t *testing.T) {
	got := EstimateTokenCost(500_000, 100_000, 2.0, 6.0)
	if math.Abs(got-1.6) > 1e-9 {
		t.Fatalf("expected 1.6, got %v", got)
	}
}
