package asupan

import (
	"fmt"

	"hitung-gizi-api/internal/calculator"
)

type PersenAsupan struct{}

func NewPersenAsupan() *PersenAsupan { return &PersenAsupan{} }
func (c *PersenAsupan) Slug() string  { return "persen-asupan" }

func (c *PersenAsupan) Validate(inputs map[string]any) error {
	for _, k := range []string{"actual_energy", "target_energy"} {
		v, err := calculator.GetFloat(inputs, k)
		if err != nil {
			return err
		}
		if err := calculator.ValidateRange(k, v, 0.1, 10000); err != nil {
			return err
		}
	}
	return nil
}

func (c *PersenAsupan) Calculate(inputs map[string]any) (calculator.CalcResult, error) {
	actE, _ := calculator.GetFloat(inputs, "actual_energy")
	tgtE, _ := calculator.GetFloat(inputs, "target_energy")

	pctE := calculator.Round((actE/tgtE)*100.0, 1)
	labelE, statusE := classifyIntake(pctE)

	metrics := []calculator.Metric{
		{Key: "energy_pct", Label: "Energi", Value: pctE, Unit: "%", Interpretation: labelE},
	}
	steps := []string{
		fmt.Sprintf("%% Energi = (%.1f / %.1f) × 100 = %.1f%% (%s)", actE, tgtE, pctE, labelE),
	}

	optPairs := []struct {
		actKey, tgtKey, label string
	}{
		{"actual_protein", "target_protein", "Protein"},
		{"actual_fat", "target_fat", "Lemak"},
		{"actual_carb", "target_carb", "Karbohidrat"},
	}

	copyParts := []string{fmt.Sprintf("Energi %.1f%% (%s)", pctE, labelE)}
	for _, p := range optPairs {
		act, _ := calculator.GetOptionalFloat(inputs, p.actKey, 0)
		tgt, _ := calculator.GetOptionalFloat(inputs, p.tgtKey, 0)
		if tgt > 0 && act >= 0 {
			pct := calculator.Round((act/tgt)*100.0, 1)
			lbl, _ := classifyIntake(pct)
			metrics = append(metrics, calculator.Metric{
				Key:            p.label + "_pct",
				Label:          p.label,
				Value:          pct,
				Unit:           "%",
				Interpretation: lbl,
			})
			steps = append(steps, fmt.Sprintf("%% %s = (%.1f / %.1f) × 100 = %.1f%% (%s)", p.label, act, tgt, pct, lbl))
			copyParts = append(copyParts, fmt.Sprintf("%s %.1f%%", p.label, pct))
		}
	}

	return calculator.CalcResult{
		Slug: c.Slug(),
		Summary: calculator.Summary{
			Headline: fmt.Sprintf("Asupan Energi %.1f%% — %s", pctE, labelE),
			Status:   statusE,
		},
		Metrics: metrics,
		Steps:   steps,
		References: []string{
			"WNPG / Kemenkes RI — Kategori Tingkat Konsumsi (<80% kurang, 80–110% cukup, >110% lebih)",
		},
		CopyText: "Persen Asupan: " + joinStrings(copyParts, " | "),
	}, nil
}

func classifyIntake(pct float64) (string, string) {
	switch {
	case pct < 80:
		return "Kurang", "danger"
	case pct <= 110:
		return "Cukup / Baik", "normal"
	default:
		return "Lebih", "warning"
	}
}

func joinStrings(parts []string, sep string) string {
	out := ""
	for i, s := range parts {
		if i > 0 {
			out += sep
		}
		out += s
	}
	return out
}
