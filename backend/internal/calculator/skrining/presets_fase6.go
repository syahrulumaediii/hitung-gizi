package skrining

import (
	"fmt"

	"hitung-gizi-api/internal/calculator"
)

func NewPNRS() *QuestionnaireCalculator {
	return NewQuestionnaire(QuestionnaireConfig{
		Slug: "skrining-pnrs",
		Name: "PNRS",
		Questions: []QuestionItem{
			{Key: "food_intake", Label: "Asupan makan <50% kebutuhan", Scores: map[string]int{"no": 0, "yes": 1}},
			{Key: "pain", Label: "Adanya nyeri bermakna", Scores: map[string]int{"no": 0, "yes": 1}},
			{Key: "pathology", Label: "Tingkat keparahan patologi", Scores: map[string]int{"mild": 0, "moderate": 1, "severe": 3}},
		},
		Thresholds: []ScoreThreshold{
			{Min: 0, Max: 0, Label: "Risiko rendah", Status: "normal", Recommendation: "Perawatan rutin & pantau berkala."},
			{Min: 1, Max: 2, Label: "Risiko sedang", Status: "warning", Recommendation: "Evaluasi asupan harian & tindak lanjut dietisien."},
			{Min: 3, Max: 5, Label: "Risiko tinggi", Status: "danger", Recommendation: "Rujuk ke dietisien untuk intervensi segera."},
		},
		References: []string{"Sermet-Gaudelus I et al. (2000) — Pediatric Nutritional Risk Score (PNRS)"},
	})
}

func NewSCAN() *QuestionnaireCalculator {
	return NewQuestionnaire(QuestionnaireConfig{
		Slug: "skrining-scan",
		Name: "SCAN",
		Questions: []QuestionItem{
			{Key: "high_risk_cancer", Label: "Jenis kanker berisiko tinggi malnutrisi?", Scores: map[string]int{"no": 0, "yes": 1}},
			{Key: "intensive_tx", Label: "Sedang menjalani terapi intensif?", Scores: map[string]int{"no": 0, "yes": 1}},
			{Key: "gi_symptoms", Label: "Ada gejala saluran cerna (mual/muntah/diare)?", Scores: map[string]int{"no": 0, "yes": 2}},
			{Key: "poor_intake", Label: "Asupan makan berkurang 1 minggu terakhir?", Scores: map[string]int{"no": 0, "yes": 2}},
			{Key: "weight_loss", Label: "Penurunan berat badan 1 bulan terakhir?", Scores: map[string]int{"no": 0, "yes": 2}},
			{Key: "undernutrition_signs", Label: "Tampak tanda fisik kurang gizi?", Scores: map[string]int{"no": 0, "yes": 2}},
		},
		Thresholds: []ScoreThreshold{
			{Min: 0, Max: 2, Label: "Risiko rendah", Status: "normal", Recommendation: "Monitor rutin setiap siklus terapi."},
			{Min: 3, Max: 10, Label: "Berisiko malnutrisi", Status: "danger", Recommendation: "Rujuk ke dietisien onkologi anak."},
		},
		References: []string{"Murphy AJ et al. (2016) — Screening Tool for Childhood Cancer (SCAN)"},
	})
}

func NewMIS() *QuestionnaireCalculator {
	return NewQuestionnaire(QuestionnaireConfig{
		Slug: "asesmen-mis",
		Name: "MIS (Malnutrition Inflammation Score)",
		Questions: []QuestionItem{
			{Key: "dry_weight", Label: "Perubahan berat badan kering pasca-HD (3–6 bulan)", Scores: map[string]int{"0": 0, "1": 1, "2": 2, "3": 3}},
			{Key: "diet", Label: "Asupan makan", Scores: map[string]int{"0": 0, "1": 1, "2": 2, "3": 3}},
			{Key: "gi", Label: "Gejala saluran cerna", Scores: map[string]int{"0": 0, "1": 1, "2": 2, "3": 3}},
			{Key: "functional", Label: "Kapasitas fungsional (terkait gizi)", Scores: map[string]int{"0": 0, "1": 1, "2": 2, "3": 3}},
			{Key: "comorb", Label: "Komorbid termasuk lama dialisis", Scores: map[string]int{"0": 0, "1": 1, "2": 2, "3": 3}},
			{Key: "fat", Label: "Cadangan lemak berkurang", Scores: map[string]int{"0": 0, "1": 1, "2": 2, "3": 3}},
			{Key: "muscle", Label: "Tanda kehilangan otot", Scores: map[string]int{"0": 0, "1": 1, "2": 2, "3": 3}},
			{Key: "bmi", Label: "Indeks Massa Tubuh", Scores: map[string]int{"0": 0, "1": 1, "2": 2, "3": 3}},
			{Key: "albumin", Label: "Albumin serum", Scores: map[string]int{"0": 0, "1": 1, "2": 2, "3": 3}},
			{Key: "tibc", Label: "TIBC serum", Scores: map[string]int{"0": 0, "1": 1, "2": 2, "3": 3}},
		},
		Thresholds: []ScoreThreshold{
			{Min: 0, Max: 5, Label: "Normal / risiko minimal", Status: "normal", Recommendation: "Monitoring rutin hemodialisis."},
			{Min: 6, Max: 10, Label: "Risiko sedang malnutrisi-inflamasi", Status: "warning", Recommendation: "Optimasi asupan energi-protein & pantau albumin."},
			{Min: 11, Max: 30, Label: "Risiko tinggi malnutrisi-inflamasi", Status: "danger", Recommendation: "Intervensi gizi ginjal intensif segera."},
		},
		References: []string{"Kalantar-Zadeh K, dkk. Am J Kidney Dis 2001;38(6):1251–1263"},
	})
}

// GLIM implements the GLIM (2019) diagnostic criteria (≥1 phenotypic + ≥1 etiologic).
type GLIM struct{}

func NewGLIM() *GLIM { return &GLIM{} }
func (c *GLIM) Slug() string { return "asesmen-glim" }

func (c *GLIM) Validate(inputs map[string]any) error {
	sev := calculator.GetOptionalString(inputs, "severity", "stage1")
	if sev != "stage1" && sev != "stage2" {
		return fmt.Errorf("invalid severity %q", sev)
	}
	return nil
}

func (c *GLIM) Calculate(inputs map[string]any) (calculator.CalcResult, error) {
	pheno := extractCheckedKeys(inputs, "phenotypic")
	etio := extractCheckedKeys(inputs, "etiologic")
	sev := calculator.GetOptionalString(inputs, "severity", "stage1")

	hasPheno := len(pheno) > 0
	hasEtio := len(etio) > 0

	var label, status, rec string
	switch {
	case !hasPheno || !hasEtio:
		label = "Tidak memenuhi kriteria malnutrisi GLIM"
		status = "normal"
		rec = "Diagnosis malnutrisi GLIM memerlukan minimal 1 kriteria fenotipik dan 1 kriteria etiologi."
	case sev == "stage2":
		label = "Malnutrisi Berat (Tahap 2)"
		status = "danger"
		rec = "Intervensi gizi intensif & monitoring ketat."
	default:
		label = "Malnutrisi Sedang (Tahap 1)"
		status = "warning"
		rec = "Susun rencana intervensi gizi & evaluasi ulang."
	}

	return calculator.CalcResult{
		Slug: c.Slug(),
		Summary: calculator.Summary{
			Headline: label,
			Status:   status,
		},
		HeroLabel: "Diagnosis GLIM",
		HeroSub:   fmt.Sprintf("Fenotipik: %d · Etiologi: %d", len(pheno), len(etio)),
		HeroValue: label,
		Metrics: []calculator.Metric{
			{Key: "phenotypic", Label: "Kriteria Fenotipik", Value: fmt.Sprintf("%d terpenuhi", len(pheno))},
			{Key: "etiologic", Label: "Kriteria Etiologi", Value: fmt.Sprintf("%d terpenuhi", len(etio))},
			{Key: "recommendation", Label: "Rekomendasi", Value: rec},
		},
		Steps: []string{
			fmt.Sprintf("Kriteria fenotipik terpenuhi: %d", len(pheno)),
			fmt.Sprintf("Kriteria etiologi terpenuhi: %d", len(etio)),
			fmt.Sprintf("Derajat yang dipilih: %s", sev),
			fmt.Sprintf("Keputusan: %s", label),
		},
		References: []string{"Cederholm T, dkk. Clin Nutr 2019;38(1):1–9"},
		CopyText:   fmt.Sprintf("GLIM: %s (Fenotipik: %d, Etiologi: %d)", label, len(pheno), len(etio)),
	}, nil
}
