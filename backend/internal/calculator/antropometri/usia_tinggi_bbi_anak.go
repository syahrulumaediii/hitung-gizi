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
	h, err := calculator.GetFloat(inputs, "height_cm")
	if err != nil {
		return err
	}
	return calculator.ValidateRange("height_cm", h, 45, 200)
}

func (c *UsiaTinggiBBIAnak) Calculate(inputs map[string]any) (calculator.CalcResult, error) {
	gender, _ := calculator.GetString(inputs, "gender")
	height, _ := calculator.GetFloat(inputs, "height_cm")

	// Determine Height-Age: check 60-month (1826 day) median height in WHO 2006 first
	max2006LMS, err := data.LookupLMS("lhfa_0_5", gender, 1826)
	if err != nil {
		return calculator.CalcResult{}, err
	}

	var (
		haMonths float64
		haSource string
	)
	if height <= max2006LMS.M {
		haDays, _, err := data.FindXForMedian("lhfa_0_5", gender, height)
		if err != nil {
			return calculator.CalcResult{}, err
		}
		haMonths = haDays / 30.4375
		haSource = "WHO 2006 (per hari)"
	} else {
		haMo, _, err := data.FindXForMedian("hfa_5_19", gender, height)
		if err != nil {
			return calculator.CalcResult{}, err
		}
		haMonths = haMo
		haSource = "WHO 2007 (per bulan)"
	}

	// BBI (first matching rule per screenshot):
	// 1. usia tinggi < 24 bln & PB 45-110 cm -> median BB/PB
	// 2. TB 65-120 cm -> median BB/TB
	// 3. selain itu -> median IMT pada usia tinggi × (TB/100)²
	var (
		bbi     float64
		bbiRule string
	)
	if haMonths < 24 && height >= 45 && height <= 110 {
		wflLMS, err := data.LookupLMS("wfl_0_2", gender, height)
		if err != nil {
			return calculator.CalcResult{}, err
		}
		bbi = wflLMS.M
		bbiRule = "Median BB/PB (WHO 2006)"
	} else if height >= 65 && height <= 120 {
		wfhLMS, err := data.LookupLMS("wfh_2_5", gender, height)
		if err != nil {
			return calculator.CalcResult{}, err
		}
		bbi = wfhLMS.M
		bbiRule = "Median BB/TB (WHO 2006)"
	} else {
		hM := height / 100.0
		if haMonths <= 60 {
			bLMS, err := data.LookupLMS("bfa_0_5", gender, haMonths*30.4375)
			if err != nil {
				return calculator.CalcResult{}, err
			}
			bbi = bLMS.M * hM * hM
			bbiRule = "Median IMT/U (WHO 2006) × TB(m)²"
		} else {
			bLMS, err := data.LookupLMS("bfa_5_19", gender, haMonths)
			if err != nil {
				return calculator.CalcResult{}, err
			}
			bbi = bLMS.M * hM * hM
			bbiRule = "Median IMT/U (WHO 2007) × TB(m)²"
		}
	}

	haMonthsR := calculator.Round(haMonths, 1)
	bbiR := calculator.Round(bbi, 1)

	return calculator.CalcResult{
		Slug: c.Slug(),
		Summary: calculator.Summary{
			Headline: fmt.Sprintf("Usia Tinggi %.1f bln | BBI %.1f kg", haMonthsR, bbiR),
			Status:   "info",
		},
		HeroLabel: "Berat badan ideal anak (BBI)",
		HeroSub:   fmt.Sprintf("Usia tinggi: %.1f bulan (%.1f tahun) · %s", haMonthsR, haMonthsR/12.0, bbiRule),
		HeroValue: fmt.Sprintf("%.1f kg", bbiR),
		Metrics: []calculator.Metric{
			{Key: "height_age_mo", Label: "Usia tinggi (Height-Age)", Value: haMonthsR, Unit: "bulan", Interpretation: fmt.Sprintf("%.1f tahun (%s)", haMonthsR/12.0, haSource)},
			{Key: "bbi_kg", Label: "BB ideal (BBI)", Value: bbiR, Unit: "kg", Interpretation: bbiRule},
		},
		Steps: []string{
			fmt.Sprintf("Panjang/tinggi badan = %.1f cm → Usia tinggi = %.1f bulan (%.1f tahun) via %s", height, haMonthsR, haMonthsR/12.0, haSource),
			fmt.Sprintf("Aturan BBI: %s = %.1f kg", bbiRule, bbiR),
		},
		References: []string{
			"WHO Child Growth Standards 2006",
			"WHO Growth Reference 2007 (5–19 tahun)",
			"PERSAGI & ASDI. Penuntun Diet dan Terapi Gizi (2025)",
		},
		CopyText: fmt.Sprintf("PB/TB %.1f cm → Usia tinggi: %.1f bln (%.1f thn) | BBI: %.1f kg (%s)", height, haMonthsR, haMonthsR/12.0, bbiR, bbiRule),
	}, nil
}
