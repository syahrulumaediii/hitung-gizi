package antropometri

import (
	"fmt"

	"hitung-gizi-api/internal/calculator"
)

type StatusGiziDewasa struct{}

func NewStatusGiziDewasa() *StatusGiziDewasa {
	return &StatusGiziDewasa{}
}

func (c *StatusGiziDewasa) Slug() string {
	return "sg-dewasa"
}

func (c *StatusGiziDewasa) Validate(inputs map[string]any) error {
	gender, err := calculator.GetString(inputs, "gender")
	if err != nil {
		return err
	}
	if gender != "male" && gender != "female" {
		return fmt.Errorf("gender must be 'male' or 'female'")
	}

	weight, err := calculator.GetFloat(inputs, "weight_kg")
	if err != nil {
		return err
	}
	if err := calculator.ValidateRange("weight_kg", weight, 1, 400); err != nil {
		return err
	}

	height, err := calculator.GetFloat(inputs, "height_cm")
	if err != nil {
		return err
	}
	if err := calculator.ValidateRange("height_cm", height, 50, 260); err != nil {
		return err
	}

	return nil
}

func (c *StatusGiziDewasa) Calculate(inputs map[string]any) (calculator.CalcResult, error) {
	gender, _ := calculator.GetString(inputs, "gender")
	weightKg, _ := calculator.GetFloat(inputs, "weight_kg")
	heightCm, _ := calculator.GetFloat(inputs, "height_cm")

	heightM := heightCm / 100.0
	bmiRaw, err := calculator.SafeDiv(weightKg, heightM*heightM)
	if err != nil {
		return calculator.CalcResult{}, err
	}
	bmi := calculator.Round(bmiRaw, 1)

	category, status := classifyBMIIndonesia(bmi)

	bbiRaw := calculator.ModifiedBrocaBBI(gender, heightCm)
	bbi := calculator.Round(bbiRaw, 1)

	bbiPctRaw, err := calculator.SafeDiv(weightKg*100.0, bbiRaw)
	if err != nil {
		return calculator.CalcResult{}, err
	}
	bbiPct := calculator.Round(bbiPctRaw, 1)

	adjRaw := calculator.AdjustedBodyWeight(weightKg, bbiRaw)
	adj := calculator.Round(adjRaw, 1)

	return calculator.CalcResult{
		Slug: c.Slug(),
		Summary: calculator.Summary{
			Headline: fmt.Sprintf("IMT %.1f kg/m² — %s", bmi, category),
			Status:   status,
		},
		Metrics: []calculator.Metric{
			{Key: "bmi", Label: "IMT", Value: bmi, Unit: "kg/m²", Interpretation: category},
			{Key: "bbi", Label: "BB Ideal (BBI)", Value: bbi, Unit: "kg"},
			{Key: "bbi_pct", Label: "% BBI", Value: bbiPct, Unit: "%"},
			{Key: "adjusted_bb", Label: "BB Adjusted", Value: adj, Unit: "kg", Interpretation: "Digunakan bila obesitas"},
		},
		Steps: []string{
			fmt.Sprintf("TB (m) = %.1f / 100 = %.2f m", heightCm, heightM),
			fmt.Sprintf("IMT = %.1f / (%.2f²) = %.2f → dibulatkan %.1f kg/m²", weightKg, heightM, bmiRaw, bmi),
			fmt.Sprintf("BBI (Broca modifikasi) = %.1f kg", bbi),
			fmt.Sprintf("%% BBI = (%.1f / %.1f) × 100 = %.1f%%", weightKg, bbiRaw, bbiPct),
			fmt.Sprintf("BB Adjusted = %.1f + 0.25 × (%.1f − %.1f) = %.1f kg", bbiRaw, weightKg, bbiRaw, adj),
		},
		References: []string{
			"Permenkes RI No. 41 Tahun 2014 (Ambang Batas IMT Indonesia)",
			"Modified Broca Formula (Berat Badan Ideal)",
		},
		CopyText: fmt.Sprintf("IMT: %.1f kg/m² (%s) | BBI: %.1f kg (%.1f%%) | BB Adj: %.1f kg", bmi, category, bbi, bbiPct, adj),
	}, nil
}

func classifyBMIIndonesia(bmi float64) (label, status string) {
	switch {
	case bmi < 17.0:
		return "Berat badan kurang tingkat berat", "danger"
	case bmi < 18.5:
		return "Berat badan kurang tingkat ringan", "warning"
	case bmi <= 25.0:
		return "Normal", "normal"
	case bmi <= 27.0:
		return "Berat badan lebih tingkat ringan", "warning"
	default:
		return "Berat badan lebih tingkat berat (obesitas)", "danger"
	}
}
