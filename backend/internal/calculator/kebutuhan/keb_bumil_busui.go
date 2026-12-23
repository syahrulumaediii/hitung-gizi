package kebutuhan

import (
	"fmt"

	"hitung-gizi-api/internal/calculator"
)

type KebutuhanBumilBusui struct{}

func NewKebutuhanBumilBusui() *KebutuhanBumilBusui { return &KebutuhanBumilBusui{} }
func (c *KebutuhanBumilBusui) Slug() string        { return "keb-bumil-busui" }

func (c *KebutuhanBumilBusui) Validate(inputs map[string]any) error {
	for _, f := range []struct {
		key      string
		min, max float64
	}{
		{"age_yr", 15, 55},
		{"weight_kg", 30, 200},
		{"height_cm", 120, 210},
	} {
		v, err := calculator.GetFloat(inputs, f.key)
		if err != nil {
			return err
		}
		if err := calculator.ValidateRange(f.key, v, f.min, f.max); err != nil {
			return err
		}
	}
	phase := calculator.GetOptionalString(inputs, "phase", "hamil_t1")
	switch phase {
	case "hamil_t1", "hamil_t2", "hamil_t3", "busui_0_6", "busui_7_12":
	default:
		return fmt.Errorf("invalid phase")
	}
	return nil
}

func (c *KebutuhanBumilBusui) Calculate(inputs map[string]any) (calculator.CalcResult, error) {
	age, _ := calculator.GetFloat(inputs, "age_yr")
	weight, _ := calculator.GetFloat(inputs, "weight_kg")
	height, _ := calculator.GetFloat(inputs, "height_cm")
	af, _ := calculator.GetOptionalFloat(inputs, "activity_factor", 1.375)
	phase := calculator.GetOptionalString(inputs, "phase", "hamil_t1")

	// Base BMR Mifflin-St Jeor (female)
	bmr := (10 * weight) + (6.25 * height) - (5 * age) - 161
	baseTEE := calculator.Round(bmr*af, 0)

	var (
		label    string
		addKcal  float64
		addPro   float64
		addFluid float64
	)
	switch phase {
	case "hamil_t1":
		label, addKcal, addPro, addFluid = "Hamil Trimester 1", 180, 1, 300
	case "hamil_t2":
		label, addKcal, addPro, addFluid = "Hamil Trimester 2", 300, 10, 300
	case "hamil_t3":
		label, addKcal, addPro, addFluid = "Hamil Trimester 3", 300, 30, 300
	case "busui_0_6":
		label, addKcal, addPro, addFluid = "Menyusui 0–6 bulan", 330, 20, 800
	default:
		label, addKcal, addPro, addFluid = "Menyusui 7–12 bulan", 400, 15, 650
	}

	totalEnergy := calculator.Round(baseTEE+addKcal, 0)
	basePro := calculator.Round(0.8*weight, 1)
	totalPro := calculator.Round(basePro+addPro, 1)
	fatG := calculator.Round((totalEnergy*0.25)/9.0, 1)
	carbG := calculator.Round((totalEnergy-(totalPro*4)-(fatG*9))/4.0, 1)
	totalFluid := calculator.Round(baseTEE+addFluid, 0)

	return calculator.CalcResult{
		Slug: c.Slug(),
		Summary: calculator.Summary{
			Headline: fmt.Sprintf("Kebutuhan %s: %.0f kkal/hari", label, totalEnergy),
			Status:   "info",
		},
		Metrics: []calculator.Metric{
			{Key: "energy", Label: "Total Energi", Value: totalEnergy, Unit: "kkal", Interpretation: fmt.Sprintf("Dasar %.0f + tambahan %.0f", baseTEE, addKcal)},
			{Key: "protein_g", Label: "Protein", Value: totalPro, Unit: "g", Interpretation: fmt.Sprintf("Dasar %.1f + %.0f g", basePro, addPro)},
			{Key: "fat_g", Label: "Lemak (25%)", Value: fatG, Unit: "g"},
			{Key: "carb_g", Label: "Karbohidrat", Value: carbG, Unit: "g"},
			{Key: "fluid_ml", Label: "Cairan", Value: totalFluid, Unit: "mL/hari", Interpretation: fmt.Sprintf("Tambahan +%.0f mL", addFluid)},
		},
		Steps: []string{
			fmt.Sprintf("BMR wanita (Mifflin-St Jeor) = %.0f kkal → TEE dasar = %.0f × %.2f = %.0f kkal", bmr, bmr, af, baseTEE),
			fmt.Sprintf("Tambahan AKG 2019 (%s): +%.0f kkal, +%.0f g protein, +%.0f mL cairan", label, addKcal, addPro, addFluid),
			fmt.Sprintf("Total: %.0f kkal | P %.1f g | L %.1f g | KH %.1f g | Cairan %.0f mL", totalEnergy, totalPro, fatG, carbG, totalFluid),
		},
		References: []string{
			"AKG 2019 (Permenkes RI No. 28 Tahun 2019) — Tambahan Gizi Ibu Hamil & Menyusui",
			"Mifflin-St Jeor (1990)",
		},
		CopyText: fmt.Sprintf("Kebutuhan %s: %.0f kkal | P %.1f g | L %.1f g | KH %.1f g | Cairan %.0f mL", label, totalEnergy, totalPro, fatG, carbG, totalFluid),
	}, nil
}
