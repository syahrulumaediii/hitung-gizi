package klinis

import (
	"fmt"
	"math"

	"hitung-gizi-api/internal/calculator"
)

type EGFRKreatinin struct{}

func NewEGFRKreatinin() *EGFRKreatinin { return &EGFRKreatinin{} }
func (c *EGFRKreatinin) Slug() string   { return "egfr-kreatinin" }

func (c *EGFRKreatinin) Validate(inputs map[string]any) error {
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
	scr, err := calculator.GetFloat(inputs, "creatinine_mg_dl")
	if err != nil {
		return err
	}
	if err := calculator.ValidateRange("creatinine_mg_dl", scr, 0.1, 30); err != nil {
		return err
	}
	formula := calculator.GetOptionalString(inputs, "formula", "ckd_epi_2021")
	if formula != "ckd_epi_2021" && formula != "cockcroft_gault" {
		return fmt.Errorf("formula must be ckd_epi_2021 or cockcroft_gault")
	}
	if formula == "cockcroft_gault" {
		w, err := calculator.GetFloat(inputs, "weight_kg")
		if err != nil {
			return fmt.Errorf("weight_kg is required for Cockcroft-Gault")
		}
		if err := calculator.ValidateRange("weight_kg", w, 20, 300); err != nil {
			return err
		}
	}
	return nil
}

func (c *EGFRKreatinin) Calculate(inputs map[string]any) (calculator.CalcResult, error) {
	gender, _ := calculator.GetString(inputs, "gender")
	age, _ := calculator.GetFloat(inputs, "age_yr")
	scr, _ := calculator.GetFloat(inputs, "creatinine_mg_dl")
	formula := calculator.GetOptionalString(inputs, "formula", "ckd_epi_2021")
	w, _ := calculator.GetOptionalFloat(inputs, "weight_kg", 60)

	var (
		val     float64
		unit    string
		stepStr string
		refStr  string
	)

	if formula == "cockcroft_gault" {
		val = ((140 - age) * w) / (72 * scr)
		if gender == "female" {
			val *= 0.85
		}
		unit = "mL/menit"
		stepStr = fmt.Sprintf("CrCl (Cockcroft-Gault) = ((140 − %.0f) × %.1f) / (72 × %.2f)%s = %.1f %s",
			age, w, scr, map[bool]string{true: " × 0.85", false: ""}[gender == "female"], val, unit)
		refStr = "Cockcroft DW & Gault MH (1976) — Creatinine Clearance"
	} else {
		// CKD-EPI 2021 race-free creatinine equation
		kappa := 0.9
		alpha := -0.302
		sexMult := 1.0
		if gender == "female" {
			kappa = 0.7
			alpha = -0.241
			sexMult = 1.012
		}
		ratio := scr / kappa
		val = 142 * math.Pow(math.Min(ratio, 1), alpha) * math.Pow(math.Max(ratio, 1), -1.200) * math.Pow(0.9938, age) * sexMult
		unit = "mL/menit/1.73m²"
		stepStr = fmt.Sprintf("eGFR (CKD-EPI 2021) dengan SCr %.2f mg/dL, umur %.0f thn = %.1f %s", scr, age, val, unit)
		refStr = "Inker LA et al. (2021) — CKD-EPI Race-Free Equation"
	}

	rounded := calculator.Round(val, 1)
	stage, status := classifyCKDStage(rounded)

	return calculator.CalcResult{
		Slug: c.Slug(),
		Summary: calculator.Summary{
			Headline: fmt.Sprintf("%.1f %s — %s", rounded, unit, stage),
			Status:   status,
		},
		Metrics: []calculator.Metric{
			{Key: "egfr", Label: "eGFR / CrCl", Value: rounded, Unit: unit, Interpretation: stage},
			{Key: "creatinine", Label: "Kreatinin Serum", Value: scr, Unit: "mg/dL"},
		},
		Steps:      []string{stepStr},
		References: []string{refStr, "KDIGO (2024) — Klasifikasi Stadium PGK/CKD (G1–G5)"},
		CopyText:   fmt.Sprintf("eGFR/CrCl: %.1f %s (%s)", rounded, unit, stage),
	}, nil
}

func classifyCKDStage(val float64) (string, string) {
	switch {
	case val >= 90:
		return "G1 (Normal atau tinggi)", "normal"
	case val >= 60:
		return "G2 (Penurunan ringan)", "info"
	case val >= 45:
		return "G3a (Penurunan ringan–sedang)", "warning"
	case val >= 30:
		return "G3b (Penurunan sedang–berat)", "warning"
	case val >= 15:
		return "G4 (Penurunan berat)", "danger"
	default:
		return "G5 (Gagal ginjal)", "danger"
	}
}
