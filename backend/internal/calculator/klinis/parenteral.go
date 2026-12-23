package klinis

import (
	"fmt"

	"hitung-gizi-api/internal/calculator"
)

type KalkulatorParenteral struct{}

func NewKalkulatorParenteral() *KalkulatorParenteral { return &KalkulatorParenteral{} }
func (c *KalkulatorParenteral) Slug() string           { return "kalkulator-parenteral" }

func (c *KalkulatorParenteral) Validate(inputs map[string]any) error {
	for _, field := range []struct {
		key      string
		min, max float64
	}{
		{"dextrose_g", 0, 1000},
		{"amino_acid_g", 0, 300},
		{"lipid_g", 0, 250},
	} {
		v, err := calculator.GetFloat(inputs, field.key)
		if err != nil {
			return err
		}
		if err := calculator.ValidateRange(field.key, v, field.min, field.max); err != nil {
			return err
		}
	}
	vol, err := calculator.GetFloat(inputs, "total_volume_l")
	if err != nil {
		return err
	}
	return calculator.ValidateRange("total_volume_l", vol, 0.25, 5.0)
}

func (c *KalkulatorParenteral) Calculate(inputs map[string]any) (calculator.CalcResult, error) {
	dexG, _ := calculator.GetFloat(inputs, "dextrose_g")
	aaG, _ := calculator.GetFloat(inputs, "amino_acid_g")
	lipG, _ := calculator.GetFloat(inputs, "lipid_g")
	volL, _ := calculator.GetFloat(inputs, "total_volume_l")
	infHrs, _ := calculator.GetOptionalFloat(inputs, "infusion_hours", 24)

	dexKcal := dexG * 3.4
	aaKcal := aaG * 4.0
	lipKcal := lipG * 10.0 // emulsion standard ~10 kcal/g lipid
	totalKcal := calculator.Round(dexKcal+aaKcal+lipKcal, 0)

	// Estimasi osmolaritas mOsm/L (Dextrose 5 mOsm/g, AA 10 mOsm/g, Lipid 1.5 mOsm/g)
	totalOsm := (dexG * 5.0) + (aaG * 10.0) + (lipG * 1.5)
	osmPerL := calculator.Round(totalOsm/volL, 0)

	route := "Aman untuk jalur perifer (<900 mOsm/L)"
	status := "normal"
	if osmPerL >= 900 {
		route = "Wajib jalur vena sentral (≥900 mOsm/L)"
		status = "warning"
	}

	npc := dexKcal + lipKcal
	nitrogen := aaG / 6.25
	npcNRatio := 0.0
	if nitrogen > 0 {
		npcNRatio = calculator.Round(npc/nitrogen, 0)
	}
	rateMlHr := calculator.Round((volL*1000.0)/infHrs, 1)

	return calculator.CalcResult{
		Slug: c.Slug(),
		Summary: calculator.Summary{
			Headline: fmt.Sprintf("PN %.0f kkal | %.0f mOsm/L — %s", totalKcal, osmPerL, route),
			Status:   status,
		},
		Metrics: []calculator.Metric{
			{Key: "total_kcal", Label: "Total Energi", Value: totalKcal, Unit: "kkal"},
			{Key: "osmolarity", Label: "Estimasi Osmolaritas", Value: osmPerL, Unit: "mOsm/L", Interpretation: route},
			{Key: "rate_ml_hr", Label: "Kecepatan Infus", Value: rateMlHr, Unit: "mL/jam"},
			{Key: "npc_n_ratio", Label: "Rasio NPC:N", Value: npcNRatio, Unit: ": 1"},
		},
		Steps: []string{
			fmt.Sprintf("Dextrose: %.0f g × 3.4 = %.0f kkal", dexG, dexKcal),
			fmt.Sprintf("Asam Amino: %.0f g × 4.0 = %.0f kkal", aaG, aaKcal),
			fmt.Sprintf("Lipid: %.0f g × 10.0 = %.0f kkal", lipG, lipKcal),
			fmt.Sprintf("Osmolaritas = ((%.0f×5)+(%.0f×10)+(%.0f×1.5)) / %.2f L = %.0f mOsm/L", dexG, aaG, lipG, volL, osmPerL),
		},
		References: []string{"ASPEN Safe Practices for Parenteral Nutrition (Batas jalur perifer ~900 mOsm/L)"},
		CopyText:   fmt.Sprintf("PN: %.0f kkal (D%.0fg, AA%.0fg, L%.0fg) | Vol %.2f L (%.1f mL/jam) | Osm %.0f mOsm/L", totalKcal, dexG, aaG, lipG, volL, rateMlHr, osmPerL),
	}, nil
}
