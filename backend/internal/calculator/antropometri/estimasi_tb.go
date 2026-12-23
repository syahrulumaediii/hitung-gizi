package antropometri

import (
	"fmt"

	"hitung-gizi-api/internal/calculator"
)

type EstimasiTB struct{}

func NewEstimasiTB() *EstimasiTB { return &EstimasiTB{} }
func (c *EstimasiTB) Slug() string { return "estimasi-tb" }

func (c *EstimasiTB) Validate(inputs map[string]any) error {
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
	method := calculator.GetOptionalString(inputs, "method", "knee_height")
	switch method {
	case "knee_height", "demispan", "armspan":
	default:
		return fmt.Errorf("method must be knee_height, demispan, or armspan")
	}
	val, err := calculator.GetFloat(inputs, "value_cm")
	if err != nil {
		return err
	}
	return calculator.ValidateRange("value_cm", val, 20, 240)
}

func (c *EstimasiTB) Calculate(inputs map[string]any) (calculator.CalcResult, error) {
	gender, _ := calculator.GetString(inputs, "gender")
	age, _ := calculator.GetFloat(inputs, "age_yr")
	method := calculator.GetOptionalString(inputs, "method", "knee_height")
	val, _ := calculator.GetFloat(inputs, "value_cm")

	var (
		est     float64
		formula string
		ref     string
	)

	switch method {
	case "demispan":
		if gender == "male" {
			est = (1.40 * val) + 57.8
			formula = fmt.Sprintf("TB = (1.40 × %.1f) + 57.8 = %.1f cm", val, est)
		} else {
			est = (1.35 * val) + 60.1
			formula = fmt.Sprintf("TB = (1.35 × %.1f) + 60.1 = %.1f cm", val, est)
		}
		ref = "Bassey (1986) — Estimasi Tinggi Badan dari Demispan"
	case "armspan":
		est = val
		formula = fmt.Sprintf("TB ≈ Rentang lengan (Armspan) = %.1f cm", val)
		ref = "WHO / Praktik Klinis Antropometri (Armspan)"
	default: // Chumlea (1985) knee height
		if gender == "male" {
			est = 64.19 - (0.04 * age) + (2.02 * val)
			formula = fmt.Sprintf("TB = 64.19 − (0.04 × %.0f) + (2.02 × %.1f) = %.1f cm", age, val, est)
		} else {
			est = 84.88 - (0.24 * age) + (1.83 * val)
			formula = fmt.Sprintf("TB = 84.88 − (0.24 × %.0f) + (1.83 × %.1f) = %.1f cm", age, val, est)
		}
		ref = "Chumlea WC et al. (1985) — Estimasi Tinggi Badan dari Tinggi Lutut"
	}

	estRounded := calculator.Round(est, 1)

	return calculator.CalcResult{
		Slug: c.Slug(),
		Summary: calculator.Summary{
			Headline: fmt.Sprintf("Estimasi Tinggi Badan: %.1f cm", estRounded),
			Status:   "info",
		},
		Metrics: []calculator.Metric{
			{Key: "estimated_height_cm", Label: "Estimasi TB", Value: estRounded, Unit: "cm"},
			{Key: "input_value_cm", Label: "Nilai Pengukuran", Value: val, Unit: "cm"},
		},
		Steps:      []string{formula},
		References: []string{ref},
		CopyText:   fmt.Sprintf("Estimasi TB (%s): %.1f cm", method, estRounded),
	}, nil
}
