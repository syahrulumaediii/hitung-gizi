package kebutuhan

import (
	"fmt"

	"hitung-gizi-api/internal/calculator"
)

type KebutuhanCairan struct{}

func NewKebutuhanCairan() *KebutuhanCairan { return &KebutuhanCairan{} }
func (c *KebutuhanCairan) Slug() string    { return "keb-cairan" }

func (c *KebutuhanCairan) Validate(inputs map[string]any) error {
	group := calculator.GetOptionalString(inputs, "group", "dewasa")
	basis := calculator.GetOptionalString(inputs, "basis", "ml_per_kg")
	// Legacy support if called with old `method` field
	if m := calculator.GetOptionalString(inputs, "method", ""); m != "" {
		switch m {
		case "holliday_segar":
			group = "anak"
		case "ml_per_kcal":
			group, basis = "dewasa", "ml_per_kcal"
		default:
			group, basis = "dewasa", "ml_per_kg"
		}
	}

	if group != "dewasa" && group != "anak" {
		return fmt.Errorf("group must be 'dewasa' or 'anak'")
	}
	if group == "dewasa" && basis == "ml_per_kcal" {
		kcal, err := calculator.GetFloat(inputs, "energy_kcal")
		if err != nil {
			return err
		}
		return calculator.ValidateRange("energy_kcal", kcal, 100, 6000)
	}

	w, err := calculator.GetFloat(inputs, "weight_kg")
	if err != nil {
		return err
	}
	if err := calculator.ValidateRange("weight_kg", w, 1, 300); err != nil {
		return err
	}
	if group == "dewasa" {
		rate, err := calculator.GetOptionalFloat(inputs, "ml_per_kg", 30)
		if err != nil {
			return err
		}
		return calculator.ValidateRange("ml_per_kg", rate, 10, 60)
	}
	return nil
}

func (c *KebutuhanCairan) Calculate(inputs map[string]any) (calculator.CalcResult, error) {
	group := calculator.GetOptionalString(inputs, "group", "dewasa")
	basis := calculator.GetOptionalString(inputs, "basis", "ml_per_kg")
	rate, _ := calculator.GetOptionalFloat(inputs, "ml_per_kg", 30)
	w, _ := calculator.GetOptionalFloat(inputs, "weight_kg", 0)
	energyKcal, _ := calculator.GetOptionalFloat(inputs, "energy_kcal", 1800)

	if m := calculator.GetOptionalString(inputs, "method", ""); m != "" {
		switch m {
		case "holliday_segar":
			group = "anak"
		case "ml_per_kcal":
			group, basis = "dewasa", "ml_per_kcal"
		case "ml_35_kg":
			group, basis, rate = "dewasa", "ml_per_kg", 35
		default:
			group, basis, rate = "dewasa", "ml_per_kg", 30
		}
	}

	var (
		totalMl float64
		formula string
		ref     string
	)

	if group == "anak" {
		if w <= 10 {
			totalMl = w * 100
		} else if w <= 20 {
			totalMl = 1000 + (w-10)*50
		} else {
			totalMl = 1500 + (w-20)*20
		}
		formula = fmt.Sprintf("Holliday-Segar (%.1f kg) = %.0f mL/hari", w, totalMl)
		ref = "Holliday MA & Segar WE (1957) — Maintenance Fluid Requirements"
	} else if basis == "ml_per_kcal" {
		totalMl = energyKcal
		formula = fmt.Sprintf("Cairan = 1 mL × %.0f kkal = %.0f mL/hari", energyKcal, totalMl)
		ref = "Standar Kebutuhan Cairan Dewasa (1 mL/kkal)"
	} else {
		totalMl = rate * w
		formula = fmt.Sprintf("Cairan = %.0f mL/kg × %.1f kg = %.0f mL/hari", rate, w, totalMl)
		ref = "Standar Kebutuhan Cairan Dewasa (mL/kg BB)"
	}

	totalRounded := calculator.Round(totalMl, 0)
	perHour := calculator.Round(totalRounded/24.0, 1)

	return calculator.CalcResult{
		Slug: c.Slug(),
		Summary: calculator.Summary{
			Headline: fmt.Sprintf("Kebutuhan Cairan: %.0f mL/hari", totalRounded),
			Status:   "info",
		},
		Metrics: []calculator.Metric{
			{Key: "fluid_ml_day", Label: "Total Harian", Value: totalRounded, Unit: "mL/hari"},
			{Key: "fluid_ml_hour", Label: "Rata-rata per Jam", Value: perHour, Unit: "mL/jam"},
		},
		Steps:      []string{formula},
		References: []string{ref},
		CopyText:   fmt.Sprintf("Kebutuhan Cairan: %.0f mL/hari (%.1f mL/jam)", totalRounded, perHour),
	}, nil
}
