package antropometri

import (
	"fmt"

	"hitung-gizi-api/internal/calculator"
	"hitung-gizi-api/internal/data"
)

type UsiaTinggiBBIAnak struct{}

func NewUsiaTinggiBBIAnak() *UsiaTinggiBBIAnak { return &UsiaTinggiBBIAnak{} }
func (c *UsiaTinggiBBIAnak) Slug() string       { return "usia-tinggi-bbi-anak" }

func (c *UsiaTinggiBBIAnak) Validate(inputs map[string]any) error {
	gender, err := calculator.GetString(inputs, "gender")
	if err != nil {
		return err
	}
	if gender != "male" && gender != "female" {
		return fmt.Errorf("gender must be 'male' or 'female'")
	}
	ageMo, err := calculator.GetFloat(inputs, "age_months")
	if err != nil {
		return err
	}
	if err := calculator.ValidateRange("age_months", ageMo, 0, 228); err != nil {
		return err
	}
	w, err := calculator.GetFloat(inputs, "weight_kg")
	if err != nil {
		return err
	}
	if err := calculator.ValidateRange("weight_kg", w, 1, 150); err != nil {
		return err
	}
	h, err := calculator.GetFloat(inputs, "height_cm")
	if err != nil {
		return err
	}
	return calculator.ValidateRange("height_cm", h, 45, 200)
}

func (c *UsiaTinggiBBIAnak) Calculate(inputs map[string]any) (calculator.CalcResult, error) {
	gender, _ := calculator.GetString(inputs, "gender")
	ageMo, _ := calculator.GetFloat(inputs, "age_months")
	weight, _ := calculator.GetFloat(inputs, "weight_kg")
	height, _ := calculator.GetFloat(inputs, "height_cm")

	var (
		haMonths float64
		bbi      float64
		note     string
	)

	if ageMo <= 60 {
		haDays, exact, err := data.FindXForMedian("lhfa_0_5", gender, height)
		if err != nil {
			return calculator.CalcResult{}, err
		}
		haMonths = calculator.Round(haDays/30.4375, 1)
		wLMS, err := data.LookupLMS("wfa_0_5", gender, haDays)
		if err != nil {
			return calculator.CalcResult{}, err
		}
		bbi = calculator.Round(wLMS.M, 1)
		if !exact {
			note = "Tinggi berada di tepi rentang kurva WHO 2006 (di-clamp ke batas)."
		}
	} else {
		haMo, exact, err := data.FindXForMedian("hfa_5_19", gender, height)
		if err != nil {
			return calculator.CalcResult{}, err
		}
		haMonths = calculator.Round(haMo, 1)
		// Weight-for-age WHO 2007 stops at 120 months; use BMI median × height² beyond 10 yr
		if haMo <= 120 {
			wLMS, err := data.LookupLMS("wfa_5_10", gender, haMo)
			if err != nil {
				return calculator.CalcResult{}, err
			}
			bbi = calculator.Round(wLMS.M, 1)
		} else {
			bLMS, err := data.LookupLMS("bfa_5_19", gender, haMo)
			if err != nil {
				return calculator.CalcResult{}, err
			}
			hM := height / 100.0
			bbi = calculator.Round(bLMS.M*hM*hM, 1)
		}
		if !exact {
			note = "Tinggi berada di tepi rentang kurva WHO 2007 (di-clamp ke batas)."
		}
	}

	bbiPct := calculator.Round((weight/bbi)*100.0, 1)
	cat, status := classifyWaterlow(bbiPct)
	steps := []string{
		fmt.Sprintf("Usia tinggi (Height-Age) untuk TB %.1f cm ≈ %.1f bulan (%.1f tahun)", height, haMonths, haMonths/12.0),
		fmt.Sprintf("BB Ideal (median WHO pada usia tinggi %.1f bln) = %.1f kg", haMonths, bbi),
		fmt.Sprintf("%% BBI (Waterlow) = (%.1f / %.1f) × 100 = %.1f%% (%s)", weight, bbi, bbiPct, cat),
	}
	if note != "" {
		steps = append(steps, note)
	}

	return calculator.CalcResult{
		Slug: c.Slug(),
		Summary: calculator.Summary{
			Headline: fmt.Sprintf("Usia Tinggi %.1f bln | BBI %.1f kg (%.1f%%)", haMonths, bbi, bbiPct),
			Status:   status,
		},
		HeroLabel: "Berat Badan Ideal Anak (BBI)",
		HeroSub:   fmt.Sprintf("Usia tinggi: %.1f bln (%.1f thn) — %s", haMonths, haMonths/12.0, cat),
		HeroValue: fmt.Sprintf("%.1f kg", bbi),
		Metrics: []calculator.Metric{
			{Key: "height_age_mo", Label: "Usia Tinggi", Value: haMonths, Unit: "bulan", Interpretation: fmt.Sprintf("%.1f tahun", haMonths/12.0)},
			{Key: "bbi_kg", Label: "BBI Anak", Value: bbi, Unit: "kg"},
			{Key: "bbi_pct", Label: "% BBI (Waterlow)", Value: bbiPct, Unit: "%", Interpretation: cat},
		},
		Steps:      steps,
		References: []string{"WHO Child Growth Standards 2006 & Reference 2007", "Kriteria Waterlow (% BBI)"},
		CopyText:   fmt.Sprintf("Usia Tinggi: %.1f bln | BBI: %.1f kg | %%BBI: %.1f%% (%s)", haMonths, bbi, bbiPct, cat),
	}, nil
}

func classifyWaterlow(pct float64) (string, string) {
	switch {
	case pct < 70:
		return "Gizi buruk", "danger"
	case pct < 80:
		return "Gizi kurang", "warning"
	case pct < 90:
		return "Gizi kurang ringan", "warning"
	case pct <= 110:
		return "Gizi baik (normal)", "normal"
	case pct <= 120:
		return "Gizi lebih (overweight)", "warning"
	default:
		return "Obesitas", "danger"
	}
}
