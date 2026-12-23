package skrining

import (
	"fmt"
	"strconv"

	"hitung-gizi-api/internal/calculator"
)

// SGA7 implements the 7-Point Subjective Global Assessment for CKD/HD patients.
type SGA7 struct{}

func NewSGA7() *SGA7 { return &SGA7{} }
func (c *SGA7) Slug() string { return "asesmen-sga-7" }

var sga7Domains = []struct {
	key, label string
}{
	{"weight_change", "Perubahan berat badan (6 bulan & 2 minggu terakhir)"},
	{"diet_intake", "Asupan makan"},
	{"gi_symptoms", "Gejala saluran cerna (mual, muntah, diare, anoreksia)"},
	{"functional_cap", "Kapasitas fungsional"},
	{"disease_comorbid", "Penyakit & kebutuhan metabolik (komorbid)"},
	{"subcutaneous_fat", "Kehilangan lemak subkutan"},
	{"muscle_mass", "Kehilangan massa otot"},
}

func parseSGA7Score(inputs map[string]any, key string) (int, error) {
	val, err := calculator.GetString(inputs, key)
	if err != nil {
		return 0, err
	}
	n, err := strconv.Atoi(val)
	if err != nil || n < 1 || n > 7 {
		return 0, fmt.Errorf("invalid 7-point score %q for %s (must be 1–7)", val, key)
	}
	return n, nil
}

func (c *SGA7) Validate(inputs map[string]any) error {
	for _, d := range sga7Domains {
		if _, err := parseSGA7Score(inputs, d.key); err != nil {
			return err
		}
	}
	if _, err := parseSGA7Score(inputs, "final_rating"); err != nil {
		return err
	}
	return nil
}

func (c *SGA7) Calculate(inputs map[string]any) (calculator.CalcResult, error) {
	domainSum := 0
	steps := make([]string, 0, len(sga7Domains)+2)

	for _, d := range sga7Domains {
		score, _ := parseSGA7Score(inputs, d.key)
		domainSum += score
		steps = append(steps, fmt.Sprintf("%s: %d/7", d.label, score))
	}

	finalScore, _ := parseSGA7Score(inputs, "final_rating")
	steps = append(steps, fmt.Sprintf("Jumlah skor 7 domain: %d/49 (rata-rata %.1f)", domainSum, float64(domainSum)/7.0))
	steps = append(steps, fmt.Sprintf("Nilai akhir SGA 7-poin: %d", finalScore))

	label := "Gizi baik"
	status := "normal"
	rec := "Pertahankan asupan gizi & evaluasi rutin sesuai protokol PGK/dialisis."

	if finalScore <= 2 {
		label = "Malnutrisi berat"
		status = "danger"
		rec = "Intervensi gizi ginjal intensif (konseling, ONS/nutrisi intradialitik sesuai indikasi) & monitoring ketat."
	} else if finalScore <= 5 {
		label = "Malnutrisi ringan–sedang"
		status = "warning"
		rec = "Optimalkan asupan energi & protein sesuai stadium PGK/HD serta evaluasi berkala."
	}

	return calculator.CalcResult{
		Slug: c.Slug(),
		Summary: calculator.Summary{
			Headline: fmt.Sprintf("SGA 7-Poin: %d — %s", finalScore, label),
			Status:   status,
		},
		HeroLabel: "Nilai akhir SGA 7-poin",
		HeroSub:   label,
		HeroValue: fmt.Sprintf("%d / 7", finalScore),
		Metrics: []calculator.Metric{
			{Key: "final_rating", Label: "Nilai Akhir SGA 7-Poin", Value: finalScore, Unit: "/ 7", Interpretation: label},
			{Key: "domain_sum", Label: "Total Skor 7 Domain", Value: domainSum, Unit: "/ 49"},
			{Key: "recommendation", Label: "Tindak Lanjut", Value: rec},
		},
		Steps:      steps,
		References: []string{"Steiber AL, dkk. J Ren Nutr 2004;14(4):191–200; KDOQI Clinical Practice Guideline for Nutrition in CKD: 2020 Update. Am J Kidney Dis 2020;76(3 Suppl 1):S1–S107"},
		CopyText:   fmt.Sprintf("SGA 7-Poin: Nilai akhir %d/7 (%s), total 7 domain %d/49 — %s", finalScore, label, domainSum, rec),
	}, nil
}
