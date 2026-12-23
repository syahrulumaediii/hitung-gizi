package klinis

import (
	"fmt"

	"hitung-gizi-api/internal/calculator"
)

type KalkulatorEnteral struct{}

func NewKalkulatorEnteral() *KalkulatorEnteral { return &KalkulatorEnteral{} }
func (c *KalkulatorEnteral) Slug() string       { return "kalkulator-enteral" }

func (c *KalkulatorEnteral) Validate(inputs map[string]any) error {
	target, err := calculator.GetFloat(inputs, "target_kcal")
	if err != nil {
		return err
	}
	if err := calculator.ValidateRange("target_kcal", target, 100, 6000); err != nil {
		return err
	}
	dens, err := calculator.GetOptionalFloat(inputs, "kcal_per_ml", 1.0)
	if err != nil {
		return err
	}
	if err := calculator.ValidateRange("kcal_per_ml", dens, 0.3, 3.0); err != nil {
		return err
	}
	feeds, err := calculator.GetOptionalFloat(inputs, "feeds_per_day", 6)
	if err != nil {
		return err
	}
	return calculator.ValidateRange("feeds_per_day", feeds, 1, 24)
}

func (c *KalkulatorEnteral) Calculate(inputs map[string]any) (calculator.CalcResult, error) {
	targetKcal, _ := calculator.GetFloat(inputs, "target_kcal")
	dens, _ := calculator.GetOptionalFloat(inputs, "kcal_per_ml", 1.0)
	feeds, _ := calculator.GetOptionalFloat(inputs, "feeds_per_day", 6)
	proPer100, _ := calculator.GetOptionalFloat(inputs, "protein_per_100ml", 4.0)
	flushMl, _ := calculator.GetOptionalFloat(inputs, "flush_water_ml", 30)

	totalVolRaw, err := calculator.SafeDiv(targetKcal, dens)
	if err != nil {
		return calculator.CalcResult{}, err
	}
	totalVol := calculator.Round(totalVolRaw, 0)
	volPerFeed := calculator.Round(totalVol/feeds, 0)
	dripRate := calculator.Round(totalVol/24.0, 1)
	totalPro := calculator.Round((totalVol/100.0)*proPer100, 1)
	totalFlush := calculator.Round(flushMl*feeds, 0)

	return calculator.CalcResult{
		Slug: c.Slug(),
		Summary: calculator.Summary{
			Headline: fmt.Sprintf("Total Enteral: %.0f mL/hari (%.0f mL × %.0f×)", totalVol, volPerFeed, feeds),
			Status:   "info",
		},
		Metrics: []calculator.Metric{
			{Key: "total_volume_ml", Label: "Volume Harian", Value: totalVol, Unit: "mL/hari"},
			{Key: "volume_per_feed", Label: "Volume per Pemberian", Value: volPerFeed, Unit: "mL"},
			{Key: "drip_rate_ml_hr", Label: "Kecepatan Drip (24 jam)", Value: dripRate, Unit: "mL/jam"},
			{Key: "protein_total_g", Label: "Estimasi Protein", Value: totalPro, Unit: "g/hari"},
			{Key: "flush_total_ml", Label: "Total Air Bilas", Value: totalFlush, Unit: "mL/hari"},
		},
		Steps: []string{
			fmt.Sprintf("Volume total = %.0f kkal / %.2f kkal/mL = %.0f mL/hari", targetKcal, dens, totalVol),
			fmt.Sprintf("Volume per pemberian = %.0f / %.0f = %.0f mL", totalVol, feeds, volPerFeed),
			fmt.Sprintf("Estimasi protein = (%.0f / 100) × %.1f g = %.1f g/hari", totalVol, proPer100, totalPro),
			fmt.Sprintf("Air bilas = %.0f mL × %.0f = %.0f mL/hari", flushMl, feeds, totalFlush),
		},
		References: []string{
			"ASPEN Enteral Nutrition Practice Recommendations",
		},
		CopyText: fmt.Sprintf("Enteral %.2f kkal/mL: %.0f mL/hari (%.0f mL × %.0f×) | Drip: %.1f mL/jam | Protein: %.1f g",
			dens, totalVol, volPerFeed, feeds, dripRate, totalPro),
	}, nil
}
