// Package jevmetrics provides lightweight binary classifier calibration
// and LLM token cost estimation helpers for evaluation pipelines.
package jevmetrics

import "math"

// BrierScore computes the mean squared error between predicted probabilities
// and binary outcomes (0 or 1). Lower values indicate better calibration.
func BrierScore(probs []float64, labels []int) float64 {
	if len(probs) == 0 || len(probs) != len(labels) {
		return math.NaN()
	}
	var sum float64
	for i := range probs {
		diff := probs[i] - float64(labels[i])
		sum += diff * diff
	}
	return sum / float64(len(probs))
}

// PrecisionRecall computes precision and recall at a given score threshold.
func PrecisionRecall(scores []float64, labels []int, threshold float64) (precision, recall float64) {
	if len(scores) == 0 || len(scores) != len(labels) {
		return 0, 0
	}
	var tp, fp, fn int
	for i := range scores {
		pred := scores[i] >= threshold
		actual := labels[i] == 1
		switch {
		case pred && actual:
			tp++
		case pred && !actual:
			fp++
		case !pred && actual:
			fn++
		}
	}
	if tp+fp > 0 {
		precision = float64(tp) / float64(tp+fp)
	}
	if tp+fn > 0 {
		recall = float64(tp) / float64(tp+fn)
	}
	return precision, recall
}

// EstimateTokenCost returns the USD cost for input and output token counts
// given per-million-token rates.
func EstimateTokenCost(inputTokens, outputTokens int, inputRatePer1M, outputRatePer1M float64) float64 {
	return (float64(inputTokens)/1_000_000.0)*inputRatePer1M + (float64(outputTokens)/1_000_000.0)*outputRatePer1M
}
