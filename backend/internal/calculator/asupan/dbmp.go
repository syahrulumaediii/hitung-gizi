package asupan

import (
	"fmt"

	"hitung-gizi-api/internal/calculator"
)

// PorsiPenukarDBMP calculates total energy & macros from Indonesian DBMP exchange portions.
type PorsiPenukarDBMP struct{}

func NewPorsiPenukarDBMP() *PorsiPenukarDBMP { return &PorsiPenukarDBMP{} }
func (c *PorsiPenukarDBMP) Slug() string     { return "porsi-penukar-dbmp" }

type dbmpGroup struct {
	key             string
	label           string
	kcal, pro, fat, carb float64
}

var dbmpGroups = []dbmpGroup{
	{"kh", "Sumber KH", 175, 4, 0, 40},
	{"hewani_rendah", "Hewani Rendah Lemak", 50, 7, 2, 0},
	{"hewani_sedang", "Hewani Sedang Lemak", 75, 7, 5, 0},
	{"hewani_tinggi", "Hewani Tinggi Lemak", 150, 7, 13, 0},
	{"nabati", "Sumber Protein Nabati", 75, 5, 3, 7},
	{"sayur_b", "Sayuran Gol. B", 25, 1, 0, 5},
	{"buah", "Buah & Gula", 50, 0, 0, 12},
	{"susu_rendah", "Susu Rendah Lemak", 125, 7, 6, 10},
	{"minyak", "Minyak / Lemak", 50, 0, 5, 0},
}

func (c *PorsiPenukarDBMP) Validate(inputs map[string]any) error {
	for _, g := range dbmpGroups {
		v, err := calculator.GetOptionalFloat(inputs, g.key, 0)
		if err != nil {
			return err
		}
		if err := calculator.ValidateRange(g.key, v, 0, 30); err != nil {
			return err
		}
	}
	return nil
}

func (c *PorsiPenukarDBMP) Calculate(inputs map[string]any) (calculator.CalcResult, error) {
	var totKcal, totPro, totFat, totCarb float64
	steps := []string{}

	for _, g := range dbmpGroups {
		qty, _ := calculator.GetOptionalFloat(inputs, g.key, 0)
		if qty <= 0 {
			continue
		}
		ek := qty * g.kcal
		pr := qty * g.pro
		fa := qty * g.fat
		cb := qty * g.carb
		totKcal += ek
		totPro += pr
		totFat += fa
		totCarb += cb
		steps = append(steps, fmt.Sprintf("%s (%.1f porsi) = %.0f kkal | P %.1f g | L %.1f g | KH %.1f g", g.label, qty, ek, pr, fa, cb))
	}

	totKcal = calculator.Round(totKcal, 0)
	totPro = calculator.Round(totPro, 1)
	totFat = calculator.Round(totFat, 1)
	totCarb = calculator.Round(totCarb, 1)

	return calculator.CalcResult{
		Slug: c.Slug(),
		Summary: calculator.Summary{
			Headline: fmt.Sprintf("Total DBMP: %.0f kkal", totKcal),
			Status:   "info",
		},
		Metrics: []calculator.Metric{
			{Key: "energy", Label: "Total Energi", Value: totKcal, Unit: "kkal"},
			{Key: "protein_g", Label: "Protein", Value: totPro, Unit: "g"},
			{Key: "fat_g", Label: "Lemak", Value: totFat, Unit: "g"},
			{Key: "carb_g", Label: "Karbohidrat", Value: totCarb, Unit: "g"},
		},
		Steps:      steps,
		References: []string{"Daftar Bahan Makanan Penukar (DBMP) — Kemenkes RI / AsDI"},
		CopyText:   fmt.Sprintf("DBMP Total: %.0f kkal | P %.1f g | L %.1f g | KH %.1f g", totKcal, totPro, totFat, totCarb),
	}, nil
}
