package skrining

import (
	"fmt"
	"math"
	"time"

	"hitung-gizi-api/internal/calculator"
	"hitung-gizi-api/internal/data"
)

// STAMP implements Screening Tool for the Assessment of Malnutrition in Paediatrics (2–17 years)
// with automatic WHO anthropometric centile/SD discrepancy scoring.
type STAMP struct{}

func NewSTAMP() *STAMP { return &STAMP{} }
func (c *STAMP) Slug() string { return "skrining-stamp" }

var stampDiagScores = map[string]int{
	"none":     0,
	"possible": 2,
	"definite": 3,
}

var stampIntakeScores = map[string]int{
	"normal":    0,
	"decreased": 2,
	"none":      3,
}

func (c *STAMP) Validate(inputs map[string]any) error {
	diag, err := calculator.GetString(inputs, "diagnosis")
	if err != nil {
		return err
	}
	if _, ok := stampDiagScores[diag]; !ok {
		return fmt.Errorf("invalid diagnosis option %q", diag)
	}
	intake, err := calculator.GetString(inputs, "intake")
	if err != nil {
		return err
	}
	if _, ok := stampIntakeScores[intake]; !ok {
		return fmt.Errorf("invalid intake option %q", intake)
	}

	// Legacy manual anthropometry support
	if _, hasBirth := inputs["birth_date"]; !hasBirth {
		if _, hasAnthro := inputs["anthropometry"]; hasAnthro {
			return nil
		}
	}

	gender, err := calculator.GetString(inputs, "gender")
	if err != nil {
		return err
	}
	if gender != "male" && gender != "female" {
		return fmt.Errorf("gender must be 'male' or 'female'")
	}
	birthStr, err := calculator.GetString(inputs, "birth_date")
	if err != nil {
		return fmt.Errorf("tanggal lahir wajib diisi")
	}
	birth, err := time.Parse("2006-01-02", birthStr)
	if err != nil {
		return fmt.Errorf("birth_date harus berformat YYYY-MM-DD")
	}
	measStr := calculator.GetOptionalString(inputs, "measure_date", time.Now().Format("2006-01-02"))
	meas, err := time.Parse("2006-01-02", measStr)
	if err != nil {
		return fmt.Errorf("measure_date harus berformat YYYY-MM-DD")
	}
	if meas.Before(birth) {
		return fmt.Errorf("tanggal pengukuran tidak boleh sebelum tanggal lahir")
	}
	months := (meas.Sub(birth).Hours() / 24.0) / 30.4375
	if months < 24 || months > 216 {
		return fmt.Errorf("usia %.1f tahun di luar rentang STAMP (2–17 tahun)", months/12.0)
	}
	w, err := calculator.GetFloat(inputs, "weight_kg")
	if err != nil {
		return err
	}
	if err := calculator.ValidateRange("weight_kg", w, 5, 200); err != nil {
		return err
	}
	h, err := calculator.GetFloat(inputs, "height_cm")
	if err != nil {
		return err
	}
	return calculator.ValidateRange("height_cm", h, 60, 220)
}

func (c *STAMP) Calculate(inputs map[string]any) (calculator.CalcResult, error) {
	diag, _ := calculator.GetString(inputs, "diagnosis")
	intake, _ := calculator.GetString(inputs, "intake")
	diagPts := stampDiagScores[diag]
	intakePts := stampIntakeScores[intake]

	var (
		anthroPts  int
		anthroNote string
	)

	if _, hasBirth := inputs["birth_date"]; !hasBirth {
		if manual, ok := inputs["anthropometry"].(string); ok {
			switch manual {
			case "discrepancy_3":
				anthroPts = 3
			case "discrepancy_1":
				anthroPts = 1
			default:
				anthroPts = 0
			}
			anthroNote = fmt.Sprintf("Antropometri manual: %d poin", anthroPts)
		}
	}

	if anthroNote == "" {
		gender, _ := calculator.GetString(inputs, "gender")
		birthStr, _ := calculator.GetString(inputs, "birth_date")
		birth, _ := time.Parse("2006-01-02", birthStr)
		measStr := calculator.GetOptionalString(inputs, "measure_date", time.Now().Format("2006-01-02"))
		meas, _ := time.Parse("2006-01-02", measStr)
		weight, _ := calculator.GetFloat(inputs, "weight_kg")
		height, _ := calculator.GetFloat(inputs, "height_cm")

		days := math.Round(meas.Sub(birth).Hours() / 24.0)
		months := days / 30.4375
		bmi := weight / math.Pow(height/100.0, 2)

		var zHFA, zBMI float64
		if months <= 60 {
			hLMS, err := data.LookupLMS("lhfa_0_5", gender, days)
			if err != nil {
				return calculator.CalcResult{}, err
			}
			bLMS, err := data.LookupLMS("bfa_0_5", gender, days)
			if err != nil {
				return calculator.CalcResult{}, err
			}
			zHFA = data.ComputeZScore(height, hLMS, false)
			zBMI = data.ComputeZScore(bmi, bLMS, true)
		} else {
			hLMS, err := data.LookupLMS("hfa_5_19", gender, months)
			if err != nil {
				return calculator.CalcResult{}, err
			}
			bLMS, err := data.LookupLMS("bfa_5_19", gender, months)
			if err != nil {
				return calculator.CalcResult{}, err
			}
			zHFA = data.ComputeZScore(height, hLMS, false)
			zBMI = data.ComputeZScore(bmi, bLMS, true)
		}

		// STAMP discrepancy rule using WHO Z-scores (1 centile space ≈ 0.67 SD; ≥2–3 spaces ≈ ≥1.34–2.0 SD)
		diff := math.Abs(zHFA - zBMI)
		if zBMI < -2.0 || diff >= 2.0 {
			anthroPts = 3
		} else if zBMI < -1.34 || diff >= 1.34 {
			anthroPts = 1
		} else {
			anthroPts = 0
		}
		anthroNote = fmt.Sprintf("WHO Z-Score (TB/U %.2f SD, IMT/U %.2f SD, selisih %.2f SD) → %d poin", zHFA, zBMI, diff, anthroPts)
	}

	total := diagPts + intakePts + anthroPts
	var label, status, rec string
	switch {
	case total <= 1:
		label, status, rec = "Risiko rendah", "normal", "Lanjutkan perawatan rutin & ulangi skrining setiap minggu."
	case total <= 3:
		label, status, rec = "Risiko sedang", "warning", "Monitor asupan makan selama 3 hari & evaluasi ulang."
	default:
		label, status, rec = "Risiko tinggi", "danger", "Rujuk ke dietisien untuk rencana asuhan gizi."
	}

	return calculator.CalcResult{
		Slug: c.Slug(),
		Summary: calculator.Summary{
			Headline: fmt.Sprintf("Skor STAMP: %d — %s", total, label),
			Status:   status,
		},
		HeroLabel: "Total skor STAMP",
		HeroSub:   label,
		HeroValue: fmt.Sprintf("%d poin", total),
		Metrics: []calculator.Metric{
			{Key: "total_score", Label: "Total Skor", Value: total, Interpretation: label},
			{Key: "diagnosis_pts", Label: "Diagnosis", Value: diagPts, Unit: "poin"},
			{Key: "intake_pts", Label: "Asupan", Value: intakePts, Unit: "poin"},
			{Key: "anthro_pts", Label: "Antropometri", Value: anthroPts, Unit: "poin"},
			{Key: "recommendation", Label: "Tindak Lanjut", Value: rec},
		},
		Steps: []string{
			fmt.Sprintf("Diagnosis: %d poin", diagPts),
			fmt.Sprintf("Asupan makan: %d poin", intakePts),
			anthroNote,
			fmt.Sprintf("Total skor = %d + %d + %d = %d (%s)", diagPts, intakePts, anthroPts, total, label),
		},
		References: []string{"McCarthy H et al. (2012) — Screening Tool for the Assessment of Malnutrition in Paediatrics (STAMP)"},
		CopyText:   fmt.Sprintf("STAMP: Skor %d (%s) — %s", total, label, rec),
	}, nil
}
