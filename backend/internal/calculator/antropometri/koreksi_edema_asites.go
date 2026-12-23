package antropometri

import (
	"fmt"

	"hitung-gizi-api/internal/calculator"
)

type KoreksiEdemaAsites struct{}

func NewKoreksiEdemaAsites() *KoreksiEdemaAsites { return &KoreksiEdemaAsites{} }
func (c *KoreksiEdemaAsites) Slug() string        { return "koreksi-edema-asites" }

var edemaDeduction = map[string]float64{
	"none":     0,
	"minimal":  1.0,
	"moderate": 5.0,
	"severe":   10.0,
}

var ascitesDeduction = map[string]float64{
	"none":     0,
	"minimal":  2.2,
	"moderate": 6.0,
	"severe":   14.0,
}

func (c *KoreksiEdemaAsites) Validate(inputs map[string]any) error {
	w, err := calculator.GetFloat(inputs, "current_weight_kg")
	if err != nil {
		return err
	}
	if err := calculator.ValidateRange("current_weight_kg", w, 1, 400); err != nil {
		return err
	}
	ed := calculator.GetOptionalString(inputs, "edema_grade", "none")
	if _, ok := edemaDeduction[ed]; !ok {
		return fmt.Errorf("invalid edema_grade")
	}
	as := calculator.GetOptionalString(inputs, "ascites_grade", "none")
	if _, ok := ascitesDeduction[as]; !ok {
		return fmt.Errorf("invalid ascites_grade")
	}
	return nil
}

func (c *KoreksiEdemaAsites) Calculate(inputs map[string]any) (calculator.CalcResult, error) {
	w, _ := calculator.GetFloat(inputs, "current_weight_kg")
	ed := calculator.GetOptionalString(inputs, "edema_grade", "none")
	as := calculator.GetOptionalString(inputs, "ascites_grade", "none")

	edKg := edemaDeduction[ed]
	asKg := ascitesDeduction[as]
	totalDed := edKg + asKg
	dry := w - totalDed
	if dry <= 0 {
		return calculator.CalcResult{}, fmt.Errorf("hasil berat badan kering <= 0 kg, periksa kembali input")
	}
	dryRounded := calculator.Round(dry, 1)

	return calculator.CalcResult{
		Slug: c.Slug(),
		Summary: calculator.Summary{
			Headline: fmt.Sprintf("BB Kering (Dry Weight): %.1f kg", dryRounded),
			Status:   "info",
		},
		Metrics: []calculator.Metric{
			{Key: "dry_weight_kg", Label: "BB Kering", Value: dryRounded, Unit: "kg"},
			{Key: "edema_deduction_kg", Label: "Koreksi Edema", Value: edKg, Unit: "kg"},
			{Key: "ascites_deduction_kg", Label: "Koreksi Asites", Value: asKg, Unit: "kg"},
			{Key: "total_deduction_kg", Label: "Total Koreksi", Value: calculator.Round(totalDed, 1), Unit: "kg"},
		},
		Steps: []string{
			fmt.Sprintf("BB Kering = %.1f − %.1f (edema) − %.1f (asites) = %.1f kg", w, edKg, asKg, dryRounded),
		},
		References: []string{
			"Academy of Nutrition and Dietetics / KDOQI — Koreksi Cairan Edema & Asites",
		},
		CopyText: fmt.Sprintf("BB Aktual: %.1f kg | Koreksi cairan: -%.1f kg | BB Kering: %.1f kg", w, totalDed, dryRounded),
	}, nil
}
