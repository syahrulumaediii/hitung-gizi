package asupan

import (
	"fmt"

	"hitung-gizi-api/internal/calculator"
	"hitung-gizi-api/internal/data"
)

type NilaiGiziBahan struct{}

func NewNilaiGiziBahan() *NilaiGiziBahan { return &NilaiGiziBahan{} }
func (c *NilaiGiziBahan) Slug() string    { return "nilai-gizi-bahan" }

func (c *NilaiGiziBahan) Validate(inputs map[string]any) error {
	q, err := calculator.GetString(inputs, "food_query")
	if err != nil {
		return fmt.Errorf("nama atau kode bahan makanan wajib diisi")
	}
	if _, found, err := data.FindTKPI(q); err != nil {
		return err
	} else if !found {
		return fmt.Errorf("bahan makanan %q tidak ditemukan di database TKPI", q)
	}
	w, err := calculator.GetFloat(inputs, "weight_g")
	if err != nil {
		return err
	}
	return calculator.ValidateRange("weight_g", w, 1, 10000)
}

func (c *NilaiGiziBahan) Calculate(inputs map[string]any) (calculator.CalcResult, error) {
	q, _ := calculator.GetString(inputs, "food_query")
	w, _ := calculator.GetFloat(inputs, "weight_g")
	overrideBDD, _ := calculator.GetOptionalFloat(inputs, "bdd_pct", 0)

	item, _, err := data.FindTKPI(q)
	if err != nil {
		return calculator.CalcResult{}, err
	}

	bdd := item.Val(item.BDD, 100)
	if overrideBDD > 0 && overrideBDD <= 100 {
		bdd = overrideBDD
	}
	edibleG := w * (bdd / 100.0)
	factor := edibleG / 100.0

	energy := calculator.Round(item.Val(item.EnergyKcal, 0)*factor, 1)
	pro := calculator.Round(item.Val(item.ProteinG, 0)*factor, 1)
	fat := calculator.Round(item.Val(item.FatG, 0)*factor, 1)
	carb := calculator.Round(item.Val(item.CarbsG, 0)*factor, 1)
	fiber := calculator.Round(item.Val(item.FiberG, 0)*factor, 1)
	calcium := calculator.Round(item.Val(item.CalciumMg, 0)*factor, 1)
	iron := calculator.Round(item.Val(item.IronMg, 0)*factor, 2)
	sodium := calculator.Round(item.Val(item.SodiumMg, 0)*factor, 1)
	potassium := calculator.Round(item.Val(item.PotassiumMg, 0)*factor, 1)
	vitC := calculator.Round(item.Val(item.VitCMg, 0)*factor, 1)

	return calculator.CalcResult{
		Slug: c.Slug(),
		Summary: calculator.Summary{
			Headline: fmt.Sprintf("%s (%.0f g): %.1f kkal", item.Name, w, energy),
			Status:   "info",
		},
		HeroLabel: fmt.Sprintf("%s · %s", item.Name, item.Code),
		HeroSub:   fmt.Sprintf("Berat kotor %.0f g · BDD %.0f%% (%.1f g dapat dimakan)", w, bdd, edibleG),
		HeroValue: fmt.Sprintf("%.1f kkal", energy),
		Metrics: []calculator.Metric{
			{Key: "energy", Label: "Energi", Value: energy, Unit: "kkal"},
			{Key: "protein", Label: "Protein", Value: pro, Unit: "g"},
			{Key: "fat", Label: "Lemak", Value: fat, Unit: "g"},
			{Key: "carbs", Label: "Karbohidrat", Value: carb, Unit: "g"},
			{Key: "fiber", Label: "Serat", Value: fiber, Unit: "g"},
			{Key: "calcium", Label: "Kalsium", Value: calcium, Unit: "mg"},
			{Key: "iron", Label: "Zat Besi", Value: iron, Unit: "mg"},
			{Key: "sodium", Label: "Natrium", Value: sodium, Unit: "mg"},
			{Key: "potassium", Label: "Kalium", Value: potassium, Unit: "mg"},
			{Key: "vit_c", Label: "Vitamin C", Value: vitC, Unit: "mg"},
		},
		Steps: []string{
			fmt.Sprintf("Bahan: %s (Kode %s, Kategori %s, Sumber %s)", item.Name, item.Code, item.Category, item.Source),
			fmt.Sprintf("Berat dapat dimakan = %.0f g × %.0f%% = %.1f g (faktor %.3f dari 100 g)", w, bdd, edibleG, factor),
			fmt.Sprintf("Energi = %.1f × %.3f = %.1f kkal | P %.1f g | L %.1f g | KH %.1f g", item.Val(item.EnergyKcal, 0), factor, energy, pro, fat, carb),
		},
		References: []string{"TKPI (Tabel Komposisi Pangan Indonesia) — Kemenkes RI"},
		CopyText:   fmt.Sprintf("%s %.0f g (BDD %.0f%%): %.1f kkal | P %.1f g | L %.1f g | KH %.1f g | Serat %.1f g", item.Name, w, bdd, energy, pro, fat, carb, fiber),
	}, nil
}
