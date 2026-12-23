package menu

import (
	"fmt"

	"hitung-gizi-api/internal/calculator"
)

type MealPlanOtomatis struct{}

func NewMealPlanOtomatis() *MealPlanOtomatis { return &MealPlanOtomatis{} }
func (c *MealPlanOtomatis) Slug() string     { return "meal-plan-otomatis" }

func (c *MealPlanOtomatis) Validate(inputs map[string]any) error {
	kcal, err := calculator.GetFloat(inputs, "target_kcal")
	if err != nil {
		return err
	}
	if err := calculator.ValidateRange("target_kcal", kcal, 800, 5000); err != nil {
		return err
	}
	freq := calculator.GetOptionalString(inputs, "meal_freq", "3_main_2_snack")
	if freq != "3_main_2_snack" && freq != "3_main_1_snack" && freq != "3_main" {
		return fmt.Errorf("invalid meal_freq")
	}
	return nil
}

func (c *MealPlanOtomatis) Calculate(inputs map[string]any) (calculator.CalcResult, error) {
	kcal, _ := calculator.GetFloat(inputs, "target_kcal")
	freq := calculator.GetOptionalString(inputs, "meal_freq", "3_main_2_snack")
	diet := calculator.GetOptionalString(inputs, "diet_type", "normal")

	// Rasio makro default berdasarkan jenis diet
	pPct, fPct, cPct := 15.0, 25.0, 60.0
	dietLabel := "Diet Normal / Seimbang"
	switch diet {
	case "dm":
		pPct, fPct, cPct = 20.0, 25.0, 55.0
		dietLabel = "Diet Diabetes Melitus (DM)"
	case "tinggi_protein":
		pPct, fPct, cPct = 20.0, 25.0, 55.0
		dietLabel = "Diet Tinggi Energi Tinggi Protein (TETP)"
	case "rendah_protein":
		pPct, fPct, cPct = 10.0, 25.0, 65.0
		dietLabel = "Diet Rendah Protein (CKD)"
	}

	proG := calculator.Round((kcal*pPct/100.0)/4.0, 1)
	fatG := calculator.Round((kcal*fPct/100.0)/9.0, 1)
	carbG := calculator.Round((kcal*cPct/100.0)/4.0, 1)

	type slot struct {
		name string
		pct  float64
	}
	var slots []slot
	switch freq {
	case "3_main":
		slots = []slot{{"Makan Pagi", 25}, {"Makan Siang", 40}, {"Makan Malam", 35}}
	case "3_main_1_snack":
		slots = []slot{{"Makan Pagi", 25}, {"Selingan", 10}, {"Makan Siang", 35}, {"Makan Malam", 30}}
	default:
		slots = []slot{{"Makan Pagi", 20}, {"Selingan Pagi", 10}, {"Makan Siang", 30}, {"Selingan Sore", 10}, {"Makan Malam", 30}}
	}

	metrics := []calculator.Metric{
		{Key: "macro_target", Label: "Target Makro", Value: fmt.Sprintf("P %.0fg | L %.0fg | KH %.0fg", proG, fatG, carbG), Interpretation: dietLabel},
	}
	steps := []string{
		fmt.Sprintf("Target %.0f kkal (%s): Protein %.0f%% (%.1f g), Lemak %.0f%% (%.1f g), KH %.0f%% (%.1f g)", kcal, dietLabel, pPct, proG, fPct, fatG, cPct, carbG),
	}

	copyParts := []string{fmt.Sprintf("Meal Plan %.0f kkal (%s)", kcal, dietLabel)}
	for _, s := range slots {
		sk := calculator.Round(kcal*(s.pct/100.0), 0)
		metrics = append(metrics, calculator.Metric{
			Key:            s.name,
			Label:          s.name,
			Value:          sk,
			Unit:           "kkal",
			Interpretation: fmt.Sprintf("%.0f%% dari total", s.pct),
		})
		steps = append(steps, fmt.Sprintf("%s (%.0f%%) = %.0f kkal", s.name, s.pct, sk))
		copyParts = append(copyParts, fmt.Sprintf("%s %.0f kkal", s.name, sk))
	}

	return calculator.CalcResult{
		Slug: c.Slug(),
		Summary: calculator.Summary{
			Headline: fmt.Sprintf("Distribusi Meal Plan %.0f kkal (%s)", kcal, dietLabel),
			Status:   "info",
		},
		Metrics:    metrics,
		Steps:      steps,
		References: []string{"Pedoman Diet / DBMP Kemenkes RI — Distribusi Energi Harian"},
		CopyText:   joinStr(copyParts, " | "),
	}, nil
}

func joinStr(parts []string, sep string) string {
	out := ""
	for i, s := range parts {
		if i > 0 {
			out += sep
		}
		out += s
	}
	return out
}
