package antropometri

import (
	"fmt"

	"hitung-gizi-api/internal/calculator"
)

type PerubahanBB struct{}

func NewPerubahanBB() *PerubahanBB { return &PerubahanBB{} }
func (c *PerubahanBB) Slug() string { return "perubahan-bb" }

func (c *PerubahanBB) Validate(inputs map[string]any) error {
	initW, err := calculator.GetFloat(inputs, "initial_weight_kg")
	if err != nil {
		return err
	}
	if err := calculator.ValidateRange("initial_weight_kg", initW, 1, 400); err != nil {
		return err
	}
	currW, err := calculator.GetFloat(inputs, "current_weight_kg")
	if err != nil {
		return err
	}
	if err := calculator.ValidateRange("current_weight_kg", currW, 1, 400); err != nil {
		return err
	}
	dur, err := calculator.GetOptionalFloat(inputs, "duration_months", 1)
	if err != nil {
		return err
	}
	return calculator.ValidateRange("duration_months", dur, 0.1, 60)
}

func (c *PerubahanBB) Calculate(inputs map[string]any) (calculator.CalcResult, error) {
	initW, _ := calculator.GetFloat(inputs, "initial_weight_kg")
	currW, _ := calculator.GetFloat(inputs, "current_weight_kg")
	durMo, _ := calculator.GetOptionalFloat(inputs, "duration_months", 1)

	diff := currW - initW
	pctRaw, err := calculator.SafeDiv(diff*100.0, initW)
	if err != nil {
		return calculator.CalcResult{}, err
	}
	pct := calculator.Round(pctRaw, 1)
	lossPct := -pct

	label, status := classifyWeightChange(lossPct, durMo)

	return calculator.CalcResult{
		Slug: c.Slug(),
		Summary: calculator.Summary{
			Headline: fmt.Sprintf("Perubahan BB %.1f%% — %s", pct, label),
			Status:   status,
		},
		Metrics: []calculator.Metric{
			{Key: "diff_kg", Label: "Selisih Berat Badan", Value: calculator.Round(diff, 1), Unit: "kg"},
			{Key: "change_pct", Label: "% Perubahan", Value: pct, Unit: "%", Interpretation: label},
			{Key: "duration_months", Label: "Periode", Value: calculator.Round(durMo, 1), Unit: "bulan"},
		},
		Steps: []string{
			fmt.Sprintf("Selisih BB = %.1f − %.1f = %.1f kg", currW, initW, diff),
			fmt.Sprintf("%% Perubahan = (%.1f / %.1f) × 100 = %.1f%% dalam %.1f bulan", diff, initW, pct, durMo),
		},
		References: []string{
			"Blackburn GL et al. (1977) — Kriteria Penurunan Berat Badan Bermakna",
			"ASPEN/AND Consensus (2012) — Karakteristik Malnutrisi",
		},
		CopyText: fmt.Sprintf("Perubahan BB: %.1f kg (%.1f%% dalam %.1f bulan) — %s", diff, pct, durMo, label),
	}, nil
}

func classifyWeightChange(lossPct, months float64) (string, string) {
	if lossPct <= 0 {
		return "Tidak ada penurunan BB", "normal"
	}
	// Ambang penurunan BB berat vs bermakna (Blackburn/ASPEN)
	switch {
	case months <= 0.25: // ~1 minggu
		if lossPct > 2 {
			return "Penurunan BB berat", "danger"
		}
		if lossPct >= 1 {
			return "Penurunan BB bermakna", "warning"
		}
	case months <= 1:
		if lossPct > 5 {
			return "Penurunan BB berat", "danger"
		}
		if lossPct >= 5 {
			return "Penurunan BB bermakna", "warning"
		}
	case months <= 3:
		if lossPct > 7.5 {
			return "Penurunan BB berat", "danger"
		}
		if lossPct >= 5 {
			return "Penurunan BB bermakna", "warning"
		}
	default: // ~6 bulan
		if lossPct > 10 {
			return "Penurunan BB berat", "danger"
		}
		if lossPct >= 7.5 {
			return "Penurunan BB bermakna", "warning"
		}
	}
	return "Penurunan BB ringan (belum bermakna)", "info"
}
