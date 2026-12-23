package skrining

import (
	"fmt"

	"hitung-gizi-api/internal/calculator"
)

// MNASF implements Mini Nutritional Assessment Short-Form (MNA-SF) with separate F1 (BMI) and F2 (Calf Circumference).
type MNASF struct{}

func NewMNASF() *MNASF { return &MNASF{} }
func (c *MNASF) Slug() string { return "skrining-mna-sf" }

var mnaSFScores = map[string]map[string]int{
	"food_intake":  {"severe": 0, "moderate": 1, "none": 2},
	"weight_loss":  {"gt_3": 0, "unk": 1, "1_3": 2, "none": 3},
	"mobility":     {"bed_chair": 0, "indoor": 1, "outdoor": 2},
	"stress_acute": {"yes": 0, "no": 2},
	"neuropsych":   {"severe": 0, "mild": 1, "none": 2},
	"bmi":          {"lt_19": 0, "19_21": 1, "21_23": 2, "gte_23": 3},
	"calf_circ":    {"lt_31": 0, "gte_31": 3},
}

func (c *MNASF) Validate(inputs map[string]any) error {
	for _, key := range []string{"food_intake", "weight_loss", "mobility", "stress_acute", "neuropsych"} {
		val, err := calculator.GetString(inputs, key)
		if err != nil {
			return err
		}
		if _, ok := mnaSFScores[key][val]; !ok {
			return fmt.Errorf("invalid option %q for %s", val, key)
		}
	}

	bmi := calculator.GetOptionalString(inputs, "bmi", "")
	cc := calculator.GetOptionalString(inputs, "calf_circ", "")
	legacy := calculator.GetOptionalString(inputs, "bmi_or_cc", "")

	if bmi == "" && cc == "" && legacy == "" {
		return fmt.Errorf("pilih salah satu: F1 (Indeks Massa Tubuh) atau F2 (Lingkar Betis)")
	}
	if bmi != "" {
		if _, ok := mnaSFScores["bmi"][bmi]; !ok {
			return fmt.Errorf("invalid option %q for bmi", bmi)
		}
	} else if cc != "" {
		if _, ok := mnaSFScores["calf_circ"][cc]; !ok {
			return fmt.Errorf("invalid option %q for calf_circ", cc)
		}
	} else if _, ok := mnaSFScores["bmi"][legacy]; !ok {
		return fmt.Errorf("invalid option %q for bmi_or_cc", legacy)
	}
	return nil
}

func (c *MNASF) Calculate(inputs map[string]any) (calculator.CalcResult, error) {
	items := []struct {
		key, label string
	}{
		{"food_intake", "A. Asupan makan"},
		{"weight_loss", "B. Penurunan BB"},
		{"mobility", "C. Mobilitas"},
		{"stress_acute", "D. Stres psikologis / penyakit akut"},
		{"neuropsych", "E. Masalah neuropsikologis"},
	}

	total := 0
	steps := make([]string, 0, 7)
	for _, it := range items {
		val, _ := calculator.GetString(inputs, it.key)
		pts := mnaSFScores[it.key][val]
		total += pts
		steps = append(steps, fmt.Sprintf("%s → %d poin", it.label, pts))
	}

	bmi := calculator.GetOptionalString(inputs, "bmi", "")
	cc := calculator.GetOptionalString(inputs, "calf_circ", "")
	legacy := calculator.GetOptionalString(inputs, "bmi_or_cc", "")

	var fPts int
	var fLabel string
	if bmi != "" {
		fPts = mnaSFScores["bmi"][bmi]
		fLabel = "F1. Indeks Massa Tubuh"
	} else if cc != "" {
		fPts = mnaSFScores["calf_circ"][cc]
		fLabel = "F2. Lingkar betis"
	} else {
		fPts = mnaSFScores["bmi"][legacy]
		fLabel = "F1. Indeks Massa Tubuh"
	}
	total += fPts
	steps = append(steps, fmt.Sprintf("%s → %d poin", fLabel, fPts))
	steps = append(steps, fmt.Sprintf("Total Skor = %d", total))

	label, status, rec := "Status gizi normal", "normal", "Pertahankan asupan & ulangi skrining berkala."
	if total <= 7 {
		label, status, rec = "Malnutrisi", "danger", "Lakukan asesmen gizi lengkap & intervensi gizi segera."
	} else if total <= 11 {
		label, status, rec = "Berisiko malnutrisi", "warning", "Lanjutkan MNA lengkap & pantau berat badan."
	}

	return calculator.CalcResult{
		Slug: c.Slug(),
		Summary: calculator.Summary{
			Headline: fmt.Sprintf("Skor MNA-SF: %d — %s", total, label),
			Status:   status,
		},
		HeroLabel: "Total skor MNA-SF",
		HeroSub:   label,
		HeroValue: fmt.Sprintf("%d poin", total),
		Metrics: []calculator.Metric{
			{Key: "total_score", Label: "Total Skor", Value: total, Interpretation: label},
			{Key: "recommendation", Label: "Tindak Lanjut", Value: rec},
		},
		Steps:      steps,
		References: []string{"Kaiser MJ, dkk. J Nutr Health Aging 2009;13(9):782–788"},
		CopyText:   fmt.Sprintf("MNA-SF: Skor %d (%s) — %s", total, label, rec),
	}, nil
}
