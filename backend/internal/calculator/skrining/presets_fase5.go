package skrining

import (
	"fmt"

	"hitung-gizi-api/internal/calculator"
)

// NewSTAMP creates the STAMP pediatric screening tool.
func NewSTAMP() *QuestionnaireCalculator {
	return NewQuestionnaire(QuestionnaireConfig{
		Slug: "skrining-stamp",
		Name: "STAMP",
		Questions: []QuestionItem{
			{Key: "diagnosis", Label: "Implikasi gizi dari diagnosis klinis", Scores: map[string]int{"none": 0, "possible": 2, "definite": 3}},
			{Key: "intake", Label: "Asupan makan anak", Scores: map[string]int{"normal": 0, "decreased": 2, "none": 3}},
			{Key: "anthropometry", Label: "Status berat & tinggi badan", Scores: map[string]int{"normal": 0, "discrepancy_1": 1, "discrepancy_3": 3}},
		},
		Thresholds: []ScoreThreshold{
			{Min: 0, Max: 1, Label: "Risiko rendah", Status: "normal", Recommendation: "Lanjutkan perawatan rutin & ulangi mingguan."},
			{Min: 2, Max: 3, Label: "Risiko sedang", Status: "warning", Recommendation: "Monitor asupan 3 hari & evaluasi ulang."},
			{Min: 4, Max: 9, Label: "Risiko tinggi", Status: "danger", Recommendation: "Rujuk ke dietisien untuk rencana asuhan gizi."},
		},
		References: []string{"McCarthy H et al. (2012) — Screening Tool for the Assessment of Malnutrition in Paediatrics (STAMP)"},
	})
}

// NewPYMS creates the Pediatric Yorkhill Malnutrition Score (PYMS).
func NewPYMS() *QuestionnaireCalculator {
	return NewQuestionnaire(QuestionnaireConfig{
		Slug: "skrining-pyms",
		Name: "PYMS",
		Questions: []QuestionItem{
			{Key: "bmi", Label: "IMT di bawah cut-off (<persentil ke-2)", Scores: map[string]int{"no": 0, "yes": 2}},
			{Key: "weight_loss", Label: "Penurunan berat badan akhir-akhir ini", Scores: map[string]int{"no": 0, "yes": 1}},
			{Key: "intake", Label: "Asupan makan berkurang ≥1 minggu", Scores: map[string]int{"no": 0, "yes": 1}},
			{Key: "acute_effect", Label: "Kondisi saat ini akan menurunkan status gizi", Scores: map[string]int{"no": 0, "yes": 2}},
		},
		Thresholds: []ScoreThreshold{
			{Min: 0, Max: 0, Label: "Risiko rendah", Status: "normal", Recommendation: "Skrining ulang tiap minggu."},
			{Min: 1, Max: 1, Label: "Risiko sedang", Status: "warning", Recommendation: "Pantau asupan makan selama 3 hari."},
			{Min: 2, Max: 7, Label: "Risiko tinggi", Status: "danger", Recommendation: "Rujuk ke dietisien segera."},
		},
		References: []string{"Gerasimidis K et al. (2010) — Paediatric Yorkhill Malnutrition Score (PYMS)"},
	})
}

// NewMNUTRIC creates the modified NUTRIC score (ICU, without IL-6).
func NewMNUTRIC() *QuestionnaireCalculator {
	return NewQuestionnaire(QuestionnaireConfig{
		Slug: "skrining-mnutric",
		Name: "mNUTRIC",
		Questions: []QuestionItem{
			{Key: "age", Label: "Usia pasien", Scores: map[string]int{"lt_50": 0, "50_74": 1, "gte_75": 2}},
			{Key: "apache_ii", Label: "Skor APACHE II", Scores: map[string]int{"lt_15": 0, "15_19": 1, "20_27": 2, "gte_28": 3}},
			{Key: "sofa", Label: "Skor SOFA", Scores: map[string]int{"lt_6": 0, "6_9": 1, "gte_10": 2}},
			{Key: "comorbidities", Label: "Jumlah komorbiditas", Scores: map[string]int{"0_1": 0, "gte_2": 1}},
			{Key: "hosp_days", Label: "Lama rawat RS sebelum ICU", Scores: map[string]int{"lt_1": 0, "gte_1": 1}},
		},
		Thresholds: []ScoreThreshold{
			{Min: 0, Max: 4, Label: "Risiko gizi rendah", Status: "normal", Recommendation: "Terapi gizi standar ICU & evaluasi berkala."},
			{Min: 5, Max: 9, Label: "Risiko gizi tinggi", Status: "danger", Recommendation: "Prioritaskan terapi gizi agresif / pemantauan ketat."},
		},
		References: []string{"Rahman A et al. (2016) — Modified NUTRIC Score for Critically Ill Patients"},
	})
}

// NRI calculates the Nutritional Risk Index (Buzby 1988).
type NRI struct{}

func NewNRI() *NRI { return &NRI{} }
func (c *NRI) Slug() string { return "skrining-nri" }

func (c *NRI) Validate(inputs map[string]any) error {
	alb, err := calculator.GetFloat(inputs, "albumin_g_dl")
	if err != nil {
		return err
	}
	if err := calculator.ValidateRange("albumin_g_dl", alb, 0.5, 6.5); err != nil {
		return err
	}
	cw, err := calculator.GetFloat(inputs, "current_weight_kg")
	if err != nil {
		return err
	}
	if err := calculator.ValidateRange("current_weight_kg", cw, 1, 400); err != nil {
		return err
	}
	uw, err := calculator.GetFloat(inputs, "usual_weight_kg")
	if err != nil {
		return err
	}
	return calculator.ValidateRange("usual_weight_kg", uw, 1, 400)
}

func (c *NRI) Calculate(inputs map[string]any) (calculator.CalcResult, error) {
	alb, _ := calculator.GetFloat(inputs, "albumin_g_dl")
	cw, _ := calculator.GetFloat(inputs, "current_weight_kg")
	uw, _ := calculator.GetFloat(inputs, "usual_weight_kg")

	ratio := cw / uw
	nri := calculator.Round((1.519*alb*10.0)+(41.7*ratio), 1)
	if ratio > 1 {
		// Standard NRI caps current/usual ratio at 1.0
		nri = calculator.Round((1.519*alb*10.0)+41.7, 1)
	}

	var label, status string
	switch {
	case nri > 100:
		label, status = "Tidak berisiko malnutrisi", "normal"
	case nri >= 97.5:
		label, status = "Risiko malnutrisi ringan", "info"
	case nri >= 83.5:
		label, status = "Risiko malnutrisi sedang", "warning"
	default:
		label, status = "Risiko malnutrisi berat", "danger"
	}

	return calculator.CalcResult{
		Slug: c.Slug(),
		Summary: calculator.Summary{
			Headline: fmt.Sprintf("NRI %.1f — %s", nri, label),
			Status:   status,
		},
		Metrics: []calculator.Metric{
			{Key: "nri", Label: "Skor NRI", Value: nri, Interpretation: label},
			{Key: "albumin_g_l", Label: "Albumin", Value: calculator.Round(alb*10, 1), Unit: "g/L"},
			{Key: "weight_ratio", Label: "Rasio BB Kini/Biasa", Value: calculator.Round(ratio*100, 1), Unit: "%"},
		},
		Steps: []string{
			fmt.Sprintf("Konversi albumin: %.2f g/dL = %.1f g/L", alb, alb*10),
			fmt.Sprintf("NRI = (1.519 × %.1f) + (41.7 × min(%.2f, 1.0)) = %.1f", alb*10, ratio, nri),
		},
		References: []string{"Buzby GP et al. (1988) — Study of Total Parenteral Nutrition (NRI)"},
		CopyText:   fmt.Sprintf("NRI: %.1f (%s) | Albumin: %.2f g/dL | BB: %.1f/%.1f kg", nri, label, alb, cw, uw),
	}, nil
}
