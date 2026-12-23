package antropometri

import (
	"fmt"
	"time"

	"hitung-gizi-api/internal/calculator"
	"hitung-gizi-api/internal/data"
)

type StatusGiziAnakRemaja struct{}

func NewStatusGiziAnakRemaja() *StatusGiziAnakRemaja { return &StatusGiziAnakRemaja{} }
func (c *StatusGiziAnakRemaja) Slug() string         { return "sg-anak-remaja" }

func (c *StatusGiziAnakRemaja) Validate(inputs map[string]any) error {
	gender, err := calculator.GetString(inputs, "gender")
	if err != nil {
		return err
	}
	if gender != "male" && gender != "female" {
		return fmt.Errorf("gender must be 'male' or 'female'")
	}
	birthStr, err := calculator.GetString(inputs, "birth_date")
	if err != nil {
		return err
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
	if months < 60 || months > 228 {
		return fmt.Errorf("usia %.1f bulan di luar rentang Anak & Remaja WHO 2007 (60–228 bulan / 5–19 tahun)", months)
	}
	w, err := calculator.GetFloat(inputs, "weight_kg")
	if err != nil {
		return err
	}
	if err := calculator.ValidateRange("weight_kg", w, 8, 250); err != nil {
		return err
	}
	h, err := calculator.GetFloat(inputs, "height_cm")
	if err != nil {
		return err
	}
	return calculator.ValidateRange("height_cm", h, 80, 220)
}

func (c *StatusGiziAnakRemaja) Calculate(inputs map[string]any) (calculator.CalcResult, error) {
	gender, _ := calculator.GetString(inputs, "gender")
	birthStr, _ := calculator.GetString(inputs, "birth_date")
	birth, _ := time.Parse("2006-01-02", birthStr)
	measStr := calculator.GetOptionalString(inputs, "measure_date", time.Now().Format("2006-01-02"))
	meas, _ := time.Parse("2006-01-02", measStr)
	weight, _ := calculator.GetFloat(inputs, "weight_kg")
	height, _ := calculator.GetFloat(inputs, "height_cm")
	reference := calculator.GetOptionalString(inputs, "reference", "who")

	var warnings []string
	if reference == "cdc" || reference == "who_cdc" {
		warnings = append(warnings, "Tabel referensi LMS CDC 2000 belum di-embed; hasil di bawah menggunakan standar resmi WHO 2007 (Permenkes RI No. 2/2020).")
	}

	months := calculator.Round((meas.Sub(birth).Hours()/24.0)/30.4375, 1)
	hM := height / 100.0
	bmi := weight / (hM * hM)

	bfaLMS, err := data.LookupLMS("bfa_5_19", gender, months)
	if err != nil {
		return calculator.CalcResult{}, err
	}
	zBFA := calculator.Round(data.ComputeZScore(bmi, bfaLMS, true), 2)
	catBFA, stBFA := classifyBFA519(zBFA)

	hfaLMS, err := data.LookupLMS("hfa_5_19", gender, months)
	if err != nil {
		return calculator.CalcResult{}, err
	}
	zHFA := calculator.Round(data.ComputeZScore(height, hfaLMS, false), 2)
	catHFA, stHFA := classifyLHFA(zHFA)

	metrics := []calculator.Metric{
		{Key: "bfa", Label: "IMT/U", Value: fmt.Sprintf("%.2f SD", zBFA), Interpretation: fmt.Sprintf("IMT %.1f · %s", bmi, catBFA)},
		{Key: "hfa", Label: "TB/U", Value: fmt.Sprintf("%.2f SD", zHFA), Interpretation: catHFA},
	}
	steps := []string{
		fmt.Sprintf("Usia: %.1f bulan (%.1f tahun) | IMT = %.2f kg/m²", months, months/12.0, bmi),
		fmt.Sprintf("IMT/U = %.2f SD (%s)", zBFA, catBFA),
		fmt.Sprintf("TB/U = %.2f SD (%s)", zHFA, catHFA),
	}

	overall := worstStatus(stBFA, stHFA)

	// BB/U is only defined by WHO 2007 up to 120 months (10 years)
	if months <= 120 {
		if wfaLMS, err := data.LookupLMS("wfa_5_10", gender, months); err == nil {
			zWFA := calculator.Round(data.ComputeZScore(weight, wfaLMS, true), 2)
			catWFA, _ := classifyWFA(zWFA)
			metrics = append(metrics, calculator.Metric{
				Key: "wfa", Label: "BB/U (≤10 thn)", Value: fmt.Sprintf("%.2f SD", zWFA), Interpretation: catWFA,
			})
			steps = append(steps, fmt.Sprintf("BB/U = %.2f SD (%s)", zWFA, catWFA))
		}
	}

	return calculator.CalcResult{
		Slug: c.Slug(),
		Summary: calculator.Summary{
			Headline: fmt.Sprintf("IMT/U %.2f SD — %s", zBFA, catBFA),
			Status:   overall,
		},
		HeroLabel: fmt.Sprintf("Status Gizi Anak & Remaja (%.1f thn)", months/12.0),
		HeroSub:   fmt.Sprintf("%s | TB/U: %s", catBFA, catHFA),
		HeroValue: fmt.Sprintf("%.2f SD", zBFA),
		Warnings:  warnings,
		Metrics:   metrics,
		Steps:     steps,
		References: []string{
			"WHO Growth Reference 2007 (5–19 Tahun) — Official LMS Tables",
			"Permenkes RI No. 2 Tahun 2020 — Standar Antropometri Anak",
		},
		CopyText: fmt.Sprintf("Status Gizi Anak/Remaja (%.1f bln): IMT/U %.2f SD (%s) | TB/U %.2f SD (%s)", months, zBFA, catBFA, zHFA, catHFA),
	}, nil
}

func classifyBFA519(z float64) (string, string) {
	switch {
	case z < -3:
		return "Gizi buruk", "danger"
	case z < -2:
		return "Gizi kurang", "warning"
	case z <= 1:
		return "Gizi baik (normal)", "normal"
	case z <= 2:
		return "Gizi lebih", "warning"
	default:
		return "Obesitas", "danger"
	}
}
