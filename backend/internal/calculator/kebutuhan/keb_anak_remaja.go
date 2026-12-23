package kebutuhan

import (
	"fmt"

	"hitung-gizi-api/internal/calculator"
)

type KebutuhanAnakRemaja struct{}

func NewKebutuhanAnakRemaja() *KebutuhanAnakRemaja { return &KebutuhanAnakRemaja{} }
func (c *KebutuhanAnakRemaja) Slug() string        { return "keb-anak-remaja" }

func lookupAKGAnakRemaja(gender, group string) (akgEntry, bool) {
	switch group {
	case "4_6_thn":
		return akgEntry{label: "4–6 tahun", refKg: 19, energy: 1400, proG: 25, fatG: 50, carbG: 220, water: 1450}, true
	case "7_9_thn":
		return akgEntry{label: "7–9 tahun", refKg: 27, energy: 1650, proG: 40, fatG: 55, carbG: 250, water: 1650}, true
	case "10_12_thn":
		if gender == "female" {
			return akgEntry{label: "10–12 tahun (Perempuan)", refKg: 38, energy: 1900, proG: 55, fatG: 65, carbG: 280, water: 1850}, true
		}
		return akgEntry{label: "10–12 tahun (Laki-laki)", refKg: 36, energy: 2000, proG: 50, fatG: 65, carbG: 300, water: 1850}, true
	case "13_15_thn":
		if gender == "female" {
			return akgEntry{label: "13–15 tahun (Perempuan)", refKg: 48, energy: 2050, proG: 65, fatG: 70, carbG: 300, water: 2100}, true
		}
		return akgEntry{label: "13–15 tahun (Laki-laki)", refKg: 50, energy: 2400, proG: 70, fatG: 80, carbG: 350, water: 2100}, true
	case "16_18_thn":
		if gender == "female" {
			return akgEntry{label: "16–18 tahun (Perempuan)", refKg: 52, energy: 2100, proG: 65, fatG: 70, carbG: 300, water: 2150}, true
		}
		return akgEntry{label: "16–18 tahun (Laki-laki)", refKg: 60, energy: 2650, proG: 75, fatG: 85, carbG: 400, water: 2300}, true
	default:
		return akgEntry{}, false
	}
}

func (c *KebutuhanAnakRemaja) Validate(inputs map[string]any) error {
	gender := calculator.GetOptionalString(inputs, "gender", "male")
	if gender != "male" && gender != "female" {
		return fmt.Errorf("gender must be 'male' or 'female'")
	}
	group := calculator.GetOptionalString(inputs, "age_group", "10_12_thn")
	if _, ok := lookupAKGAnakRemaja(gender, group); !ok {
		return fmt.Errorf("invalid age_group")
	}
	w, err := calculator.GetOptionalFloat(inputs, "weight_kg", 0)
	if err != nil {
		return err
	}
	if w > 0 {
		return calculator.ValidateRange("weight_kg", w, 10, 150)
	}
	return nil
}

func (c *KebutuhanAnakRemaja) Calculate(inputs map[string]any) (calculator.CalcResult, error) {
	gender := calculator.GetOptionalString(inputs, "gender", "male")
	group := calculator.GetOptionalString(inputs, "age_group", "10_12_thn")
	mode := calculator.GetOptionalString(inputs, "calc_mode", "akg")
	w, _ := calculator.GetOptionalFloat(inputs, "weight_kg", 0)

	ref, _ := lookupAKGAnakRemaja(gender, group)
	factor := 1.0
	modeLabel := "AKG 2019 standar"
	steps := []string{
		fmt.Sprintf("Acuan AKG 2019 (%s, BB standar %.0f kg): %.0f kkal | P %.0f g | L %.0f g | KH %.0f g | Air %.0f mL",
			ref.label, ref.refKg, ref.energy, ref.proG, ref.fatG, ref.carbG, ref.water),
	}

	if mode == "by_weight" && w > 0 {
		factor = w / ref.refKg
		modeLabel = fmt.Sprintf("Disesuaikan BB aktual (%.1f / %.0f kg)", w, ref.refKg)
		steps = append(steps, fmt.Sprintf("Faktor koreksi BB = %.1f / %.0f = %.2f", w, ref.refKg, factor))
	}

	energy := calculator.Round(ref.energy*factor, 0)
	pro := calculator.Round(ref.proG*factor, 1)
	fat := calculator.Round(ref.fatG*factor, 1)
	carb := calculator.Round(ref.carbG*factor, 1)
	water := calculator.Round(ref.water*factor, 0)

	return calculator.CalcResult{
		Slug: c.Slug(),
		Summary: calculator.Summary{
			Headline: fmt.Sprintf("Kebutuhan Anak/Remaja (%s): %.0f kkal/hari", ref.label, energy),
			Status:   "info",
		},
		HeroLabel: fmt.Sprintf("Kebutuhan Energi (%s)", ref.label),
		HeroSub:   modeLabel,
		HeroValue: fmt.Sprintf("%.0f kkal", energy),
		Metrics: []calculator.Metric{
			{Key: "energy", Label: "Energi", Value: energy, Unit: "kkal"},
			{Key: "protein_g", Label: "Protein", Value: pro, Unit: "g"},
			{Key: "fat_g", Label: "Lemak", Value: fat, Unit: "g"},
			{Key: "carb_g", Label: "Karbohidrat", Value: carb, Unit: "g"},
			{Key: "water_ml", Label: "Air / Cairan", Value: water, Unit: "mL/hari"},
		},
		Steps:      steps,
		References: []string{"AKG 2019 (Permenkes RI No. 28 Tahun 2019) — Anak & Remaja"},
		CopyText:   fmt.Sprintf("Keb. Anak/Remaja %s (%s): %.0f kkal | P %.1f g | L %.1f g | KH %.1f g | Air %.0f mL", ref.label, modeLabel, energy, pro, fat, carb, water),
	}, nil
}
