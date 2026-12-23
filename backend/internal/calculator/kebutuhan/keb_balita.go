package kebutuhan

import (
	"fmt"

	"hitung-gizi-api/internal/calculator"
)

// akgEntry represents one official row from AKG 2019 (Permenkes RI No. 28/2019).
type akgEntry struct {
	label  string
	refKg  float64
	energy float64
	proG   float64
	fatG   float64
	carbG  float64
	water  float64
}

var akgBalita = map[string]akgEntry{
	"0_5_bln":  {label: "0–5 bulan", refKg: 6, energy: 550, proG: 9, fatG: 31, carbG: 59, water: 700},
	"6_11_bln": {label: "6–11 bulan", refKg: 9, energy: 800, proG: 15, fatG: 35, carbG: 105, water: 900},
	"1_3_thn":  {label: "1–3 tahun", refKg: 13, energy: 1350, proG: 20, fatG: 45, carbG: 215, water: 1150},
	"4_6_thn":  {label: "4–6 tahun", refKg: 19, energy: 1400, proG: 25, fatG: 50, carbG: 220, water: 1450},
}

type KebutuhanBalita struct{}

func NewKebutuhanBalita() *KebutuhanBalita { return &KebutuhanBalita{} }
func (c *KebutuhanBalita) Slug() string    { return "keb-balita" }

func (c *KebutuhanBalita) Validate(inputs map[string]any) error {
	group := calculator.GetOptionalString(inputs, "age_group", "1_3_thn")
	if _, ok := akgBalita[group]; !ok {
		return fmt.Errorf("invalid age_group")
	}
	w, err := calculator.GetOptionalFloat(inputs, "weight_kg", 0)
	if err != nil {
		return err
	}
	if w > 0 {
		return calculator.ValidateRange("weight_kg", w, 1, 50)
	}
	return nil
}

func (c *KebutuhanBalita) Calculate(inputs map[string]any) (calculator.CalcResult, error) {
	group := calculator.GetOptionalString(inputs, "age_group", "1_3_thn")
	mode := calculator.GetOptionalString(inputs, "calc_mode", "akg")
	w, _ := calculator.GetOptionalFloat(inputs, "weight_kg", 0)

	ref := akgBalita[group]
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
			Headline: fmt.Sprintf("Kebutuhan Balita (%s): %.0f kkal/hari", ref.label, energy),
			Status:   "info",
		},
		HeroLabel: fmt.Sprintf("Kebutuhan Energi Balita (%s)", ref.label),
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
		References: []string{"AKG 2019 (Permenkes RI No. 28 Tahun 2019) — Bayi & Balita"},
		CopyText:   fmt.Sprintf("Keb. Balita %s (%s): %.0f kkal | P %.1f g | L %.1f g | KH %.1f g | Air %.0f mL", ref.label, modeLabel, energy, pro, fat, carb, water),
	}, nil
}
