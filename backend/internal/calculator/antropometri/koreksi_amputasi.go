package antropometri

import (
	"fmt"

	"hitung-gizi-api/internal/calculator"
)

type KoreksiAmputasi struct{}

func NewKoreksiAmputasi() *KoreksiAmputasi { return &KoreksiAmputasi{} }
func (c *KoreksiAmputasi) Slug() string    { return "koreksi-amputasi" }

// Osterkamp (1995) body segment percentages.
var amputationPct = map[string]float64{
	"none":      0,
	"hand":      0.7,
	"forearm":   2.3,
	"entire_arm": 5.0,
	"foot":      1.5,
	"below_knee": 5.9,
	"entire_leg": 16.0,
}

func (c *KoreksiAmputasi) Validate(inputs map[string]any) error {
	w, err := calculator.GetFloat(inputs, "current_weight_kg")
	if err != nil {
		return err
	}
	if err := calculator.ValidateRange("current_weight_kg", w, 1, 400); err != nil {
		return err
	}
	for _, key := range []string{"left_arm", "right_arm", "left_leg", "right_leg"} {
		seg := calculator.GetOptionalString(inputs, key, "none")
		if _, ok := amputationPct[seg]; !ok {
			return fmt.Errorf("invalid segment %q for %s", seg, key)
		}
	}
	return nil
}

func (c *KoreksiAmputasi) Calculate(inputs map[string]any) (calculator.CalcResult, error) {
	w, _ := calculator.GetFloat(inputs, "current_weight_kg")
	la := amputationPct[calculator.GetOptionalString(inputs, "left_arm", "none")]
	ra := amputationPct[calculator.GetOptionalString(inputs, "right_arm", "none")]
	ll := amputationPct[calculator.GetOptionalString(inputs, "left_leg", "none")]
	rl := amputationPct[calculator.GetOptionalString(inputs, "right_leg", "none")]

	totalPct := calculator.Round(la+ra+ll+rl, 1)
	if totalPct >= 90 {
		return calculator.CalcResult{}, fmt.Errorf("total persentase amputasi tidak valid (%.1f%%)", totalPct)
	}
	estFull := calculator.Round(w/(1.0-(totalPct/100.0)), 1)

	return calculator.CalcResult{
		Slug: c.Slug(),
		Summary: calculator.Summary{
			Headline: fmt.Sprintf("Estimasi BB Penuh: %.1f kg (amputasi %.1f%%)", estFull, totalPct),
			Status:   "info",
		},
		Metrics: []calculator.Metric{
			{Key: "estimated_full_weight_kg", Label: "Estimasi BB Penuh", Value: estFull, Unit: "kg"},
			{Key: "total_amputation_pct", Label: "Total % Amputasi", Value: totalPct, Unit: "%"},
			{Key: "current_weight_kg", Label: "BB Aktual", Value: w, Unit: "kg"},
		},
		Steps: []string{
			fmt.Sprintf("Total %% segmen hilang = %.1f%%", totalPct),
			fmt.Sprintf("BB penuh = %.1f / (1 − %.3f) = %.1f kg", w, totalPct/100.0, estFull),
		},
		References: []string{"Osterkamp LK (1995) — Current perspective on assessment of human body proportions"},
		CopyText:   fmt.Sprintf("Koreksi Amputasi: BB aktual %.1f kg, hilang %.1f%% → Estimasi BB penuh %.1f kg", w, totalPct, estFull),
	}, nil
}
