package asupan

import (
	"fmt"
	"math"

	"hitung-gizi-api/internal/calculator"
)

// PorsiPenukarDBMP calculates daily DBMP exchange portions from target energy & optional protein/fat.
type PorsiPenukarDBMP struct{}

func NewPorsiPenukarDBMP() *PorsiPenukarDBMP { return &PorsiPenukarDBMP{} }
func (c *PorsiPenukarDBMP) Slug() string     { return "porsi-penukar-dbmp" }

func roundHalf(v float64) float64 {
	if v <= 0 {
		return 0
	}
	return math.Round(v*2) / 2
}

func (c *PorsiPenukarDBMP) Validate(inputs map[string]any) error {
	kcal, err := calculator.GetFloat(inputs, "target_kcal")
	if err != nil {
		return err
	}
	if err := calculator.ValidateRange("target_kcal", kcal, 600, 6000); err != nil {
		return err
	}
	pro, err := calculator.GetOptionalFloat(inputs, "protein_g", 0)
	if err != nil {
		return err
	}
	if pro < 0 || pro > 500 {
		return fmt.Errorf("protein_g must be between 0 and 500")
	}
	fat, err := calculator.GetOptionalFloat(inputs, "fat_g", 0)
	if err != nil {
		return err
	}
	if fat < 0 || fat > 300 {
		return fmt.Errorf("fat_g must be between 0 and 300")
	}
	return nil
}

func (c *PorsiPenukarDBMP) Calculate(inputs map[string]any) (calculator.CalcResult, error) {
	kcal, _ := calculator.GetFloat(inputs, "target_kcal")
	proG, _ := calculator.GetOptionalFloat(inputs, "protein_g", 0)
	fatG, _ := calculator.GetOptionalFloat(inputs, "fat_g", 0)

	if proG <= 0 {
		proG = calculator.Round((kcal*0.15)/4.0, 1)
	}
	if fatG <= 0 {
		fatG = calculator.Round((kcal*0.25)/9.0, 1)
	}
	remKcal := kcal - (proG*4.0 + fatG*9.0)
	if remKcal < 0 {
		remKcal = 0
	}
	carbG := calculator.Round(remKcal/4.0, 1)

	// Sayur B (25/1/0/5), Buah (50/0/0/12), Susu rendah lemak (125/7/6/10), Lauk nabati (75/5/3/7) ditetapkan dulu.
	sayurP, buahP, susuP, nabatiP := 3.0, 4.0, 1.0, 3.0
	if kcal < 1500 {
		sayurP, buahP, susuP, nabatiP = 2.0, 3.0, 1.0, 2.0
	} else if kcal >= 2500 {
		sayurP, buahP, susuP, nabatiP = 4.0, 5.0, 1.0, 3.5
	}

	fixedPro := sayurP*1 + susuP*7 + nabatiP*5
	fixedFat := susuP*6 + nabatiP*3
	fixedCarb := sayurP*5 + buahP*12 + susuP*10 + nabatiP*7

	// Makanan pokok (175/4/0/40) dari sisa karbohidrat / 40
	pokokP := roundHalf((carbG - fixedCarb) / 40.0)
	// Lauk hewani lemak sedang (75/7/5/0) dari sisa protein / 7
	hewaniP := roundHalf((proG - fixedPro - pokokP*4.0) / 7.0)
	// Minyak (50/0/5/0) dari sisa lemak / 5
	minyakP := roundHalf((fatG - fixedFat - hewaniP*5.0) / 5.0)

	actKcal := pokokP*175 + hewaniP*75 + nabatiP*75 + sayurP*25 + buahP*50 + susuP*125 + minyakP*50
	actPro := pokokP*4 + hewaniP*7 + nabatiP*5 + sayurP*1 + susuP*7
	actFat := hewaniP*5 + nabatiP*3 + susuP*6 + minyakP*5
	actCarb := pokokP*40 + nabatiP*7 + sayurP*5 + buahP*12 + susuP*10

	steps := []string{
		fmt.Sprintf("Target Makro: Energi %.0f kkal | Protein %.1f g | Lemak %.1f g | KH %.1f g", kcal, proG, fatG, carbG),
		fmt.Sprintf("Penukar ditetapkan dulu: Sayur B %.1f P · Buah %.1f P · Susu rendah lemak %.1f P · Lauk nabati %.1f P", sayurP, buahP, susuP, nabatiP),
		fmt.Sprintf("Makanan pokok = (%.1f - %.1f) ÷ 40 → %.1f penukar", carbG, fixedCarb, pokokP),
		fmt.Sprintf("Lauk hewani lemak sedang = (%.1f - %.1f - %.1f) ÷ 7 → %.1f penukar", proG, fixedPro, pokokP*4.0, hewaniP),
		fmt.Sprintf("Minyak = (%.1f - %.1f - %.1f) ÷ 5 → %.1f penukar", fatG, fixedFat, hewaniP*5.0, minyakP),
		fmt.Sprintf("Aktual dari penukar: %.0f kkal | P %.1f g | L %.1f g | KH %.1f g", actKcal, actPro, actFat, actCarb),
		fmt.Sprintf("Pembagian waktu makan (~20/10/30/10/30%%): Pagi %.0f kkal · Selingan Pagi %.0f kkal · Siang %.0f kkal · Selingan Sore %.0f kkal · Malam %.0f kkal",
			kcal*0.20, kcal*0.10, kcal*0.30, kcal*0.10, kcal*0.30),
	}

	return calculator.CalcResult{
		Slug: c.Slug(),
		Summary: calculator.Summary{
			Headline: fmt.Sprintf("Pembagian DBMP %.0f kkal (Aktual %.0f kkal)", kcal, actKcal),
			Status:   "info",
		},
		HeroLabel: "Total Aktual Penukar DBMP",
		HeroSub:   fmt.Sprintf("Target %.0f kkal · P %.0fg · L %.0fg · KH %.0fg", kcal, actPro, actFat, actCarb),
		HeroValue: fmt.Sprintf("%.0f kkal", actKcal),
		Metrics: []calculator.Metric{
			{Key: "pokok", Label: "Makanan Pokok", Value: pokokP, Unit: "penukar", Interpretation: fmt.Sprintf("%.0f kkal", pokokP*175)},
			{Key: "hewani", Label: "Lauk Hewani (Sedang)", Value: hewaniP, Unit: "penukar", Interpretation: fmt.Sprintf("%.0f kkal", hewaniP*75)},
			{Key: "nabati", Label: "Lauk Nabati", Value: nabatiP, Unit: "penukar", Interpretation: fmt.Sprintf("%.0f kkal", nabatiP*75)},
			{Key: "sayur", Label: "Sayur B", Value: sayurP, Unit: "penukar", Interpretation: fmt.Sprintf("%.0f kkal", sayurP*25)},
			{Key: "buah", Label: "Buah", Value: buahP, Unit: "penukar", Interpretation: fmt.Sprintf("%.0f kkal", buahP*50)},
			{Key: "susu", Label: "Susu Rendah Lemak", Value: susuP, Unit: "penukar", Interpretation: fmt.Sprintf("%.0f kkal", susuP*125)},
			{Key: "minyak", Label: "Minyak", Value: minyakP, Unit: "penukar", Interpretation: fmt.Sprintf("%.0f kkal", minyakP*50)},
		},
		Steps: steps,
		References: []string{
			"Kementerian Kesehatan RI. Daftar Bahan Makanan Penukar. 2014",
		},
		CopyText: fmt.Sprintf("DBMP %.0f kkal: Pokok %.1fP, Hewani %.1fP, Nabati %.1fP, Sayur B %.1fP, Buah %.1fP, Susu RL %.1fP, Minyak %.1fP (Aktual %.0f kkal)",
			kcal, pokokP, hewaniP, nabatiP, sayurP, buahP, susuP, minyakP, actKcal),
	}, nil
}
