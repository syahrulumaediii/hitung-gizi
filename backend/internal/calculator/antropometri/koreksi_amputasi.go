package antropometri

import (
	"fmt"

	"hitung-gizi-api/internal/calculator"
)

type KoreksiAmputasi struct{}

func NewKoreksiAmputasi() *KoreksiAmputasi { return &KoreksiAmputasi{} }
func (c *KoreksiAmputasi) Slug() string    { return "koreksi-amputasi" }

// Osterkamp (1995) body segment percentages.
var amputationPct = map[string]float64{
	"none":       0,
	"hand":       0.7,
	"forearm":    2.3,
	"entire_arm": 5.0,
	"foot":       1.5,
	"below_knee": 5.9,
	"entire_leg": 16.0,
}

func (c *KoreksiAmputasi) Validate(inputs map[string]any) error {
	w, err := calculator.GetFloat(inputs, "current_weight_kg")
	if err != nil {
		return err
	}
	if err := calculator.ValidateRange("current_weight_kg", w, 1, 400); err != nil {
		return err
	}
	h, err := calculator.GetOptionalFloat(inputs, "height_cm", 0)
	if err != nil {
		return err
	}
	if h > 0 {
		if err := calculator.ValidateRange("height_cm", h, 50, 260); err != nil {
			return err
		}
	}
	return nil
}

func (c *KoreksiAmputasi) Calculate(inputs map[string]any) (calculator.CalcResult, error) {
	gender := calculator.GetOptionalString(inputs, "gender", "male")
	w, _ := calculator.GetFloat(inputs, "current_weight_kg")
	h, _ := calculator.GetOptionalFloat(inputs, "height_cm", 0)

	var totalPct float64
	// New multi-select format: right_side & left_side arrays (largest per limb per side)
	if _, hasRight := inputs["right_side"]; hasRight || inputs["left_side"] != nil {
		totalPct += maxLimbPct(inputs["right_side"])
		totalPct += maxLimbPct(inputs["left_side"])
	} else {
		// Backward compat with old 4-select format
		la := amputationPct[calculator.GetOptionalString(inputs, "left_arm", "none")]
		ra := amputationPct[calculator.GetOptionalString(inputs, "right_arm", "none")]
		ll := amputationPct[calculator.GetOptionalString(inputs, "left_leg", "none")]
		rl := amputationPct[calculator.GetOptionalString(inputs, "right_leg", "none")]
		totalPct = la + ra + ll + rl
	}

	totalPct = calculator.Round(totalPct, 1)
	if totalPct >= 90 {
		return calculator.CalcResult{}, fmt.Errorf("total persentase amputasi tidak valid (%.1f%%)", totalPct)
	}

	factor := 1.0 - (totalPct / 100.0)
	estFull := calculator.Round(w/factor, 1)

	metrics := []calculator.Metric{
		{Key: "estimated_full_weight_kg", Label: "BB utuh estimasi", Value: estFull, Unit: "kg"},
		{Key: "total_amputation_pct", Label: "Total % bagian hilang (p)", Value: totalPct, Unit: "%"},
		{Key: "current_weight_kg", Label: "BB aktual", Value: w, Unit: "kg"},
	}
	steps := []string{
		fmt.Sprintf("Total %% bagian hilang (p) = %.1f%% (per sisi & per anggota gerak diambil bagian terbesar)", totalPct),
		fmt.Sprintf("BB utuh estimasi = %.1f ÷ (1 − %.3f) = %.1f kg", w, totalPct/100.0, estFull),
	}
	copyText := fmt.Sprintf("Koreksi Amputasi (p=%.1f%%): BB aktual %.1f kg → BB utuh %.1f kg", totalPct, w, estFull)
	status := "info"

	if h > 0 {
		hM := h / 100.0
		bmiCorr := calculator.Round(estFull/(hM*hM), 1)
		bmiCat, bmiSt := classifyBMIIndonesia(bmiCorr)
		bbiRaw := calculator.ModifiedBrocaBBI(gender, h)
		bbiAdj := calculator.Round(bbiRaw*factor, 1)
		status = bmiSt

		metrics = append(metrics,
			calculator.Metric{Key: "corrected_bmi", Label: "IMT terkoreksi", Value: bmiCorr, Unit: "kg/m²", Interpretation: bmiCat},
			calculator.Metric{Key: "adjusted_bbi", Label: "BBI disesuaikan", Value: bbiAdj, Unit: "kg", Interpretation: fmt.Sprintf("BBI utuh %.1f kg", calculator.Round(bbiRaw, 1))},
		)
		steps = append(steps,
			fmt.Sprintf("IMT terkoreksi = %.1f ÷ (%.2f²) = %.1f kg/m² (%s)", estFull, hM, bmiCorr, bmiCat),
			fmt.Sprintf("BBI disesuaikan = %.1f × (1 − %.3f) = %.1f kg", bbiRaw, totalPct/100.0, bbiAdj),
		)
		copyText += fmt.Sprintf(" | IMT terkoreksi: %.1f kg/m² (%s) | BBI disesuaikan: %.1f kg", bmiCorr, bmiCat, bbiAdj)
	}

	return calculator.CalcResult{
		Slug:       c.Slug(),
		Summary:    calculator.Summary{Headline: fmt.Sprintf("BB utuh estimasi: %.1f kg (amputasi %.1f%%)", estFull, totalPct), Status: status},
		HeroLabel:  "BB utuh estimasi",
		HeroSub:    fmt.Sprintf("Bagian hilang %.1f%% · BB aktual %.1f kg", totalPct, w),
		HeroValue:  fmt.Sprintf("%.1f kg", estFull),
		Metrics:    metrics,
		Steps:      steps,
		References: []string{"Osterkamp LK. J Am Diet Assoc 1995;95(2):215–218", "Lahner CR. S Afr J Clin Nutr 2019;32(2):28–31"},
		CopyText:   copyText,
	}, nil
}

func maxLimbPct(raw any) float64 {
	arr, ok := raw.([]any)
	if !ok {
		return 0
	}
	maxArm, maxLeg := 0.0, 0.0
	for _, item := range arr {
		s, ok := item.(string)
		if !ok {
			continue
		}
		pct := amputationPct[s]
		switch s {
		case "hand", "forearm", "entire_arm":
			if pct > maxArm {
				maxArm = pct
			}
		case "foot", "below_knee", "entire_leg":
			if pct > maxLeg {
				maxLeg = pct
			}
		}
	}
	return maxArm + maxLeg
}
