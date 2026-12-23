package kebutuhan

import (
	"fmt"

	"hitung-gizi-api/internal/calculator"
)

type KebutuhanGiziDewasa struct{}

func NewKebutuhanGiziDewasa() *KebutuhanGiziDewasa {
	return &KebutuhanGiziDewasa{}
}

func (c *KebutuhanGiziDewasa) Slug() string {
	return "keb-dewasa"
}

func (c *KebutuhanGiziDewasa) Validate(inputs map[string]any) error {
	gender, err := calculator.GetString(inputs, "gender")
	if err != nil {
		return err
	}
	if gender != "male" && gender != "female" {
		return fmt.Errorf("gender must be 'male' or 'female'")
	}

	age, err := calculator.GetFloat(inputs, "age_yr")
	if err != nil {
		return err
	}
	if err := calculator.ValidateRange("age_yr", age, 18, 120); err != nil {
		return err
	}

	weight, err := calculator.GetFloat(inputs, "weight_kg")
	if err != nil {
		return err
	}
	if err := calculator.ValidateRange("weight_kg", weight, 20, 400); err != nil {
		return err
	}

	height, err := calculator.GetFloat(inputs, "height_cm")
	if err != nil {
		return err
	}
	if err := calculator.ValidateRange("height_cm", height, 100, 250); err != nil {
		return err
	}

	method := calculator.GetOptionalString(inputs, "method", "mifflin")
	switch method {
	case "mifflin", "harris_benedict", "per_kg":
	default:
		return fmt.Errorf("method must be one of: mifflin, harris_benedict, per_kg")
	}

	af, err := calculator.GetOptionalFloat(inputs, "activity_factor", 1.2)
	if err != nil {
		return err
	}
	if err := calculator.ValidateRange("activity_factor", af, 1.0, 2.5); err != nil {
		return err
	}

	sf, err := calculator.GetOptionalFloat(inputs, "stress_factor", 1.0)
	if err != nil {
		return err
	}
	if err := calculator.ValidateRange("stress_factor", sf, 0.8, 2.5); err != nil {
		return err
	}

	fatPct, err := calculator.GetOptionalFloat(inputs, "fat_pct", 25)
	if err != nil {
		return err
	}
	if err := calculator.ValidateRange("fat_pct", fatPct, 10, 45); err != nil {
		return err
	}

	return nil
}

func (c *KebutuhanGiziDewasa) Calculate(inputs map[string]any) (calculator.CalcResult, error) {
	gender, _ := calculator.GetString(inputs, "gender")
	age, _ := calculator.GetFloat(inputs, "age_yr")
	actualWeight, _ := calculator.GetFloat(inputs, "weight_kg")
	heightCm, _ := calculator.GetFloat(inputs, "height_cm")

	method := calculator.GetOptionalString(inputs, "method", "mifflin")
	weightMode := calculator.GetOptionalString(inputs, "weight_mode", "auto")
	af, _ := calculator.GetOptionalFloat(inputs, "activity_factor", 1.2)
	sf, _ := calculator.GetOptionalFloat(inputs, "stress_factor", 1.0)
	targetKcal, _ := calculator.GetOptionalFloat(inputs, "target_kcal", 0)
	proteinMode := calculator.GetOptionalString(inputs, "protein_mode", "g_per_kg")
	proteinVal, _ := calculator.GetOptionalFloat(inputs, "protein_value", 1.0)
	fatPct, _ := calculator.GetOptionalFloat(inputs, "fat_pct", 25)
	kcalPerKg, _ := calculator.GetOptionalFloat(inputs, "kcal_per_kg", 30)
	fluidMode := calculator.GetOptionalString(inputs, "fluid_mode", "ml_per_kcal")

	heightM := heightCm / 100.0
	bmi := actualWeight / (heightM * heightM)
	bbi := calculator.ModifiedBrocaBBI(gender, heightCm)
	adj := calculator.AdjustedBodyWeight(actualWeight, bbi)

	usedWeight, usedWeightLabel := selectWeight(weightMode, actualWeight, bbi, adj, bmi)

	var (
		bmr        float64
		methodName string
		bmrFormula string
	)

	switch method {
	case "harris_benedict":
		methodName = "Harris-Benedict (1919)"
		if gender == "male" {
			bmr = 66.5 + (13.75 * usedWeight) + (5.003 * heightCm) - (6.775 * age)
			bmrFormula = fmt.Sprintf("BMR = 66.5 + (13.75 × %.1f) + (5.003 × %.1f) − (6.775 × %.0f) = %.0f kkal", usedWeight, heightCm, age, bmr)
		} else {
			bmr = 655.1 + (9.563 * usedWeight) + (1.850 * heightCm) - (4.676 * age)
			bmrFormula = fmt.Sprintf("BMR = 655.1 + (9.563 × %.1f) + (1.850 × %.1f) − (4.676 × %.0f) = %.0f kkal", usedWeight, heightCm, age, bmr)
		}
	case "per_kg":
		methodName = "kkal/kg BB"
		bmr = kcalPerKg * usedWeight
		bmrFormula = fmt.Sprintf("Energi dasar = %.0f kkal/kg × %.1f kg = %.0f kkal", kcalPerKg, usedWeight, bmr)
	default:
		methodName = "Mifflin-St Jeor (1990)"
		if gender == "male" {
			bmr = (10 * usedWeight) + (6.25 * heightCm) - (5 * age) + 5
			bmrFormula = fmt.Sprintf("BMR = (10 × %.1f) + (6.25 × %.1f) − (5 × %.0f) + 5 = %.0f kkal", usedWeight, heightCm, age, bmr)
		} else {
			bmr = (10 * usedWeight) + (6.25 * heightCm) - (5 * age) - 161
			bmrFormula = fmt.Sprintf("BMR = (10 × %.1f) + (6.25 × %.1f) − (5 × %.0f) − 161 = %.0f kkal", usedWeight, heightCm, age, bmr)
		}
	}

	tee := bmr * af * sf
	if method == "per_kg" {
		// kkal/kg is already total energy baseline; still allow target adjustment.
		tee = bmr
	}
	totalEnergy := calculator.Round(tee+targetKcal, 0)
	if totalEnergy < 800 {
		return calculator.CalcResult{}, fmt.Errorf("hasil energi terlalu rendah (%.0f kkal), periksa kembali input", totalEnergy)
	}

	var proteinG float64
	if proteinMode == "pct" {
		proteinG = calculator.Round((totalEnergy*(proteinVal/100.0))/4.0, 1)
	} else {
		proteinG = calculator.Round(proteinVal*usedWeight, 1)
	}
	proteinPct := calculator.Round((proteinG*4.0*100.0)/totalEnergy, 1)

	fatG := calculator.Round((totalEnergy*(fatPct/100.0))/9.0, 1)
	carbKcal := totalEnergy - (proteinG * 4.0) - (fatG * 9.0)
	if carbKcal < 0 {
		carbKcal = 0
	}
	carbG := calculator.Round(carbKcal/4.0, 1)
	carbPct := calculator.Round((carbG*4.0*100.0)/totalEnergy, 1)

	var fluidMl float64
	switch fluidMode {
	case "ml_per_kg":
		fluidMl = calculator.Round(30*usedWeight, 0)
	case "none":
		fluidMl = 0
	default:
		fluidMl = calculator.Round(totalEnergy, 0)
	}

	metrics := []calculator.Metric{
		{Key: "bmr", Label: "Energi Basal (BMR)", Value: calculator.Round(bmr, 0), Unit: "kkal", Interpretation: methodName},
		{Key: "energy", Label: "Total Energi", Value: totalEnergy, Unit: "kkal", Interpretation: fmt.Sprintf("BB dipakai: %s (%.1f kg)", usedWeightLabel, usedWeight)},
		{Key: "protein_g", Label: "Protein", Value: proteinG, Unit: "g", Interpretation: fmt.Sprintf("%.1f%% energi", proteinPct)},
		{Key: "fat_g", Label: "Lemak", Value: fatG, Unit: "g", Interpretation: fmt.Sprintf("%.1f%% energi", fatPct)},
		{Key: "carb_g", Label: "Karbohidrat", Value: carbG, Unit: "g", Interpretation: fmt.Sprintf("%.1f%% energi", carbPct)},
	}
	if fluidMode != "none" {
		metrics = append(metrics, calculator.Metric{
			Key:   "fluid_ml",
			Label: "Kebutuhan Cairan",
			Value: fluidMl,
			Unit:  "mL/hari",
		})
	}

	steps := []string{
		fmt.Sprintf("Metode: %s | BB dipakai: %s (%.1f kg)", methodName, usedWeightLabel, usedWeight),
		bmrFormula,
	}
	if method != "per_kg" {
		steps = append(steps, fmt.Sprintf("TEE = %.0f × AF(%.2f) × SF(%.2f) = %.0f kkal", bmr, af, sf, tee))
	}
	if targetKcal != 0 {
		steps = append(steps, fmt.Sprintf("Target = %.0f + (%.0f) = %.0f kkal", tee, targetKcal, totalEnergy))
	}
	steps = append(steps,
		fmt.Sprintf("Protein = %.1f g (%.1f%%) | Lemak = %.1f g (%.1f%%) | KH = %.1f g (%.1f%%)", proteinG, proteinPct, fatG, fatPct, carbG, carbPct),
	)

	copyText := fmt.Sprintf("Energi: %.0f kkal | P: %.1f g (%.1f%%) | L: %.1f g (%.1f%%) | KH: %.1f g (%.1f%%)",
		totalEnergy, proteinG, proteinPct, fatG, fatPct, carbG, carbPct)
	if fluidMode != "none" {
		copyText += fmt.Sprintf(" | Cairan: %.0f mL", fluidMl)
	}

	return calculator.CalcResult{
		Slug: c.Slug(),
		Summary: calculator.Summary{
			Headline: fmt.Sprintf("Kebutuhan Energi %.0f kkal/hari", totalEnergy),
			Status:   "info",
		},
		Metrics: metrics,
		Steps:   steps,
		References: []string{
			"Mifflin MD et al. (1990) — Resting Energy Expenditure",
			"Harris JA & Benedict FG (1919) — Basal Metabolism",
			"IOM DRI (2005) — Distribusi Makronutrien",
		},
		CopyText: copyText,
	}, nil
}

func selectWeight(mode string, actual, bbi, adj, bmi float64) (float64, string) {
	switch mode {
	case "actual":
		return actual, "Aktual"
	case "bbi":
		return bbi, "Ideal (BBI)"
	case "adjusted":
		return adj, "Adjusted"
	default:
		if bmi > 27.0 {
			return adj, "Adjusted (otomatis, IMT >27)"
		}
		return actual, "Aktual (otomatis)"
	}
}
