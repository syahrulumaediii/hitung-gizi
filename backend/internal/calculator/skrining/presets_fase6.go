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
		Name: "MIS (Ginjal/HD)",
		Questions: []QuestionItem{
			{Key: "dry_weight", Label: "Perubahan BB kering (3–6 bln)", Scores: map[string]int{"0": 0, "1": 1, "2": 2, "3": 3}},
			{Key: "diet", Label: "Asupan makan", Scores: map[string]int{"0": 0, "1": 1, "2": 2, "3": 3}},
			{Key: "gi", Label: "Gejala GI", Scores: map[string]int{"0": 0, "1": 1, "2": 2, "3": 3}},
			{Key: "functional", Label: "Kapasitas fungsional", Scores: map[string]int{"0": 0, "1": 1, "2": 2, "3": 3}},
			{Key: "comorb", Label: "Komorbiditas & lama HD", Scores: map[string]int{"0": 0, "1": 1, "2": 2, "3": 3}},
			{Key: "fat", Label: "Cadangan lemak subkutan", Scores: map[string]int{"0": 0, "1": 1, "2": 2, "3": 3}},
			{Key: "muscle", Label: "Tanda wasting otot", Scores: map[string]int{"0": 0, "1": 1, "2": 2, "3": 3}},
			{Key: "bmi", Label: "IMT (kg/m²)", Scores: map[string]int{"0": 0, "1": 1, "2": 2, "3": 3}},
			{Key: "albumin", Label: "Albumin serum (g/dL)", Scores: map[string]int{"0": 0, "1": 1, "2": 2, "3": 3}},
			{Key: "tibc", Label: "TIBC (mg/dL)", Scores: map[string]int{"0": 0, "1": 1, "2": 2, "3": 3}},
		},
		Thresholds: []ScoreThreshold{
			{Min: 0, Max: 5, Label: "Normal / risiko minimal", Status: "normal", Recommendation: "Monitoring rutin hemodialisis."},
			{Min: 6, Max: 10, Label: "Risiko sedang malnutrisi-inflamasi", Status: "warning", Recommendation: "Optimasi asupan energi-protein & pantau albumin."},
			{Min: 11, Max: 30, Label: "Risiko tinggi malnutrisi-inflamasi", Status: "danger", Recommendation: "Intervensi gizi ginjal intensif segera."},
		},
		References: []string{"Kalantar-Zadeh K et al. (2001) — Malnutrition-Inflammation Score (MIS)"},
	})
}

func NewPGSGASF() *QuestionnaireCalculator {
	return NewQuestionnaire(QuestionnaireConfig{
		Slug: "skrining-pg-sga-sf",
		Name: "PG-SGA SF",
		Questions: []QuestionItem{
			{Key: "box1_weight", Label: "Kotak 1: Penurunan BB", Scores: map[string]int{"0": 0, "1": 1, "2": 2, "3": 3, "4": 4}},
			{Key: "box2_intake", Label: "Kotak 2: Asupan makan", Scores: map[string]int{"0": 0, "1": 1, "2": 2, "3": 3, "4": 4}},
			{Key: "box3_symptoms", Label: "Kotak 3: Gejala berdampak nutrisi", Scores: map[string]int{"0": 0, "1": 1, "2": 2, "3": 3, "6": 6}},
			{Key: "box4_activity", Label: "Kotak 4: Aktivitas & fungsi", Scores: map[string]int{"0": 0, "1": 1, "2": 2, "3": 3}},
		},
		Thresholds: []ScoreThreshold{
			{Min: 0, Max: 1, Label: "Tidak memerlukan intervensi", Status: "normal", Recommendation: "Skrining ulang rutin selama terapi."},
			{Min: 2, Max: 3, Label: "Edukasi pasien & keluarga", Status: "info", Recommendation: "Berikan edukasi gizi & manajemen gejala."},
			{Min: 4, Max: 8, Label: "Memerlukan intervensi dietisien", Status: "warning", Recommendation: "Rujuk ke dietisien untuk rencana terapi gizi."},
			{Min: 9, Max: 36, Label: "Kebutuhan kritis intervensi gizi", Status: "danger", Recommendation: "Intervensi gizi & manajemen gejala segera."},
		},
		References: []string{"Ottery FD / Pt-Global — Patient-Generated SGA Short Form"},
	})
}

func NewPGSGAFull() *QuestionnaireCalculator {
	return NewQuestionnaire(QuestionnaireConfig{
		Slug: "asesmen-pg-sga",
		Name: "PG-SGA Full",
		Questions: []QuestionItem{
			{Key: "sf_score", Label: "Skor pasien (Box 1–4)", Scores: map[string]int{"0_1": 1, "2_3": 3, "4_8": 6, "9_plus": 10}},
			{Key: "disease", Label: "Worksheet 2: Penyakit & usia", Scores: map[string]int{"0": 0, "1": 1, "2": 2, "3": 3}},
			{Key: "metabolic", Label: "Worksheet 3: Stres metabolik (demam/kortikosteroid)", Scores: map[string]int{"0": 0, "1": 1, "2": 2, "3": 3}},
			{Key: "physical", Label: "Worksheet 4: Defisit pemeriksaan fisik", Scores: map[string]int{"0": 0, "1": 1, "2": 2, "3": 3}},
		},
		Thresholds: []ScoreThreshold{
			{Min: 0, Max: 1, Label: "Triase 0–1: Tidak perlu intervensi", Status: "normal", Recommendation: "Re-asesmen rutin."},
			{Min: 2, Max: 3, Label: "Triase 2–3: Edukasi pasien", Status: "info", Recommendation: "Edukasi & intervensi farmakologi gejala bila perlu."},
			{Min: 4, Max: 8, Label: "Triase 4–8: Intervensi dietisien", Status: "warning", Recommendation: "Asuhan gizi terstruktur oleh dietisien."},
			{Min: 9, Max: 30, Label: "Triase ≥9: Kritis (intervensi segera)", Status: "danger", Recommendation: "Intervensi gizi intensif & koordinasi tim medis."},
		},
		References: []string{"Bauer J et al. (2002) — Use of the scored PG-SGA as a nutrition assessment tool"},
	})
}

// GLIM implements the GLIM (2019) diagnostic criteria (≥1 phenotypic + ≥1 etiologic).
type GLIM struct{}

func NewGLIM() *GLIM { return &GLIM{} }
func (c *GLIM) Slug() string { return "asesmen-glim" }

func (c *GLIM) Validate(inputs map[string]any) error {
	for _, k := range []string{"pheno_weight", "pheno_bmi", "pheno_muscle", "etio_intake", "etio_inflam"} {
		v := calculator.GetOptionalString(inputs, k, "none")
		if v == "" {
			return fmt.Errorf("%s is invalid", k)
		}
	}
	return nil
}

func (c *GLIM) Calculate(inputs map[string]any) (calculator.CalcResult, error) {
	pw := calculator.GetOptionalString(inputs, "pheno_weight", "none")
	pb := calculator.GetOptionalString(inputs, "pheno_bmi", "none")
	pm := calculator.GetOptionalString(inputs, "pheno_muscle", "none")
	ei := calculator.GetOptionalString(inputs, "etio_intake", "no")
	ef := calculator.GetOptionalString(inputs, "etio_inflam", "no")

	hasPheno := pw != "none" || pb != "none" || pm != "none"
	hasSevere := pw == "severe" || pb == "severe" || pm == "severe"
	hasEtio := ei == "yes" || ef == "yes"

	var label, status, rec string
	switch {
	case !hasPheno || !hasEtio:
		label = "Tidak memenuhi kriteria malnutrisi GLIM"
		status = "normal"
		rec = "Wajib ada minimal 1 kriteria fenotipik dan 1 kriteria etiologi."
	case hasSevere:
		label = "Malnutrisi Berat (GLIM Stage 2)"
		status = "danger"
		rec = "Intervensi gizi intensif & monitoring ketat."
	default:
		label = "Malnutrisi Sedang (GLIM Stage 1)"
		status = "warning"
		rec = "Susun rencana intervensi gizi & evaluasi ulang."
	}

	return calculator.CalcResult{
		Slug: c.Slug(),
		Summary: calculator.Summary{
			Headline: label,
			Status:   status,
		},
		Metrics: []calculator.Metric{
			{Key: "phenotypic", Label: "Kriteria Fenotipik", Value: map[bool]string{true: "Terpenuhi", false: "Tidak"}[hasPheno]},
			{Key: "etiologic", Label: "Kriteria Etiologi", Value: map[bool]string{true: "Terpenuhi", false: "Tidak"}[hasEtio]},
			{Key: "recommendation", Label: "Rekomendasi", Value: rec},
		},
		Steps: []string{
			fmt.Sprintf("Fenotipik: BB=%s, IMT=%s, Massa otot=%s", pw, pb, pm),
			fmt.Sprintf("Etiologi: Asupan turun=%s, Inflamasi=%s", ei, ef),
			fmt.Sprintf("Keputusan: %s", label),
		},
		References: []string{"Cederholm T et al. (2019) — GLIM Criteria for the Diagnosis of Malnutrition"},
		CopyText:   fmt.Sprintf("GLIM: %s (Fenotipik: %v, Etiologi: %v)", label, hasPheno, hasEtio),
	}, nil
}
