# jev-metrics-go

Lightweight Go helpers for classifier calibration (Brier score, precision/recall at threshold) and LLM token cost estimation in CI evaluation pipelines.

Documentation and interactive calculators are available at [https://jev-ai.org/](https://jev-ai.org/).

## Install

```bash
go get github.com/Jennifer249/jev-metrics-go@v0.1.0
```

## Usage

```go
score := jevmetrics.BrierScore([]float64{0.9, 0.1}, []int{1, 0})
p, r := jevmetrics.PrecisionRecall([]float64{0.9, 0.4}, []int{1, 1}, 0.5)
cost := jevmetrics.EstimateTokenCost(250_000, 50_000, 1.5, 6.0)
```

## License

MIT
