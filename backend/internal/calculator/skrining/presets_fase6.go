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

func NewNRS2002() *QuestionnaireCalculator {
	return NewQuestionnaire(QuestionnaireConfig{
		Slug: "skrining-nrs2002",
		Name: "NRS 2002",
		Questions: []QuestionItem{
			{Key: "nutrition_status", Label: "Gangguan status gizi", Scores: map[string]int{"normal": 0, "mild": 1, "moderate": 2, "severe": 3}},
			{Key: "disease_severity", Label: "Tingkat keparahan penyakit", Scores: map[string]int{"normal": 0, "mild": 1, "moderate": 2, "severe": 3}},
			{Key: "age_70_plus", Label: "Usia ≥70 tahun?", Scores: map[string]int{"no": 0, "yes": 1}},
		},
		Thresholds: []ScoreThreshold{
			{Min: 0, Max: 2, Label: "Tidak berisiko malnutrisi", Status: "normal", Recommendation: "Lakukan skrining ulang mingguan."},
			{Min: 3, Max: 7, Label: "Berisiko malnutrisi", Status: "danger", Recommendation: "Susun rencana asuhan gizi (ADIME) segera."},
		},
		References: []string{"Kondrup J et al. (2003) — ESPEN NRS 2002"},
	})
}

func NewMNAFull() *QuestionnaireCalculator {
	return NewQuestionnaire(QuestionnaireConfig{
		Slug: "skrining-mna",
		Name: "MNA Full",
		Questions: []QuestionItem{
			{Key: "mna_sf_score", Label: "Skor bagian skrining (MNA-SF 0–14)", Scores: map[string]int{"0_7": 6, "8_11": 10, "12_14": 13}},
			{Key: "independent", Label: "Tinggal mandiri (tidak di panti)?", Scores: map[string]int{"no": 0, "yes": 1}},
			{Key: "meds_gt3", Label: "Konsumsi >3 obat resep per hari?", Scores: map[string]int{"yes": 0, "no": 1}},
			{Key: "pressure_sore", Label: "Ada luka tekan / ulkus kulit?", Scores: map[string]int{"yes": 0, "no": 1}},
			{Key: "full_meals", Label: "Jumlah makan lengkap per hari", Scores: map[string]int{"1": 0, "2": 1, "3": 2}},
			{Key: "protein_intake", Label: "Asupan protein harian (susu/kacang/daging)", Scores: map[string]int{"low": 0, "mid": 1, "high": 2}},
			{Key: "fruit_veg", Label: "Konsumsi ≥2 porsi buah/sayur per hari?", Scores: map[string]int{"no": 0, "yes": 1}},
			{Key: "fluid", Label: "Asupan cairan per hari", Scores: map[string]int{"lt_3": 0, "3_5": 1, "gt_5": 2}},
			{Key: "feeding_mode", Label: "Cara makan", Scores: map[string]int{"assisted": 0, "self_diff": 1, "self": 2}},
			{Key: "self_nutrition", Label: "Persepsi status gizi sendiri", Scores: map[string]int{"malnourished": 0, "unsure": 1, "good": 2}},
			{Key: "self_health", Label: "Persepsi kesehatan dibanding sebaya", Scores: map[string]int{"worse": 0, "same": 1, "better": 2}},
		},
		Thresholds: []ScoreThreshold{
			{Min: 0, Max: 16, Label: "Malnutrisi", Status: "danger", Recommendation: "Intervensi gizi intensif & monitoring ketat."},
			{Min: 17, Max: 23, Label: "Berisiko malnutrisi", Status: "warning", Recommendation: "Tingkatkan asupan energi-protein & evaluasi ulang."},
			{Min: 24, Max: 30, Label: "Status gizi normal", Status: "normal", Recommendation: "Pertahankan pola makan seimbang."},
		},
		References: []string{"Guigoz Y et al. (1994) — Mini Nutritional Assessment (MNA Full)"},
	})
}

func NewSGA() *QuestionnaireCalculator {
	return NewQuestionnaire(QuestionnaireConfig{
		Slug: "asesmen-sga",
		Name: "SGA",
		Questions: []QuestionItem{
			{Key: "weight_change", Label: "Perubahan berat badan", Scores: map[string]int{"A": 0, "B": 1, "C": 2}},
			{Key: "diet_intake", Label: "Asupan makan", Scores: map[string]int{"A": 0, "B": 1, "C": 2}},
			{Key: "gi_symptoms", Label: "Gejala GI menetap (>2 minggu)", Scores: map[string]int{"A": 0, "B": 1, "C": 2}},
			{Key: "functional_cap", Label: "Kapasitas fungsional", Scores: map[string]int{"A": 0, "B": 1, "C": 2}},
			{Key: "physical_exam", Label: "Pemeriksaan fisik (lemak/otot/edema)", Scores: map[string]int{"A": 0, "B": 1, "C": 2}},
		},
		Thresholds: []ScoreThreshold{
			{Min: 0, Max: 2, Label: "SGA A — Status gizi baik", Status: "normal", Recommendation: "Pertahankan asupan & monitor rutin."},
			{Min: 3, Max: 6, Label: "SGA B — Malnutrisi ringan–sedang", Status: "warning", Recommendation: "Berikan terapi gizi & evaluasi berkala."},
			{Min: 7, Max: 10, Label: "SGA C — Malnutrisi berat", Status: "danger", Recommendation: "Intervensi gizi agresif & monitoring ketat."},
		},
		References: []string{"Detsky AS et al. (1987) — Subjective Global Assessment (SGA)"},
	})
}

func NewSGA7() *QuestionnaireCalculator {
	return NewQuestionnaire(QuestionnaireConfig{
		Slug: "asesmen-sga-7",
		Name: "SGA 7-Poin (Ginjal)",
		Questions: []QuestionItem{
			{Key: "weight", Label: "Riwayat berat badan (1–7)", Scores: map[string]int{"1": 1, "3": 3, "5": 5, "7": 7}},
			{Key: "intake", Label: "Asupan makan (1–7)", Scores: map[string]int{"1": 1, "3": 3, "5": 5, "7": 7}},
			{Key: "gi", Label: "Gejala GI (1–7)", Scores: map[string]int{"1": 1, "3": 3, "5": 5, "7": 7}},
			{Key: "func", Label: "Kapasitas fungsional (1–7)", Scores: map[string]int{"1": 1, "3": 3, "5": 5, "7": 7}},
			{Key: "fat", Label: "Cadangan lemak subkutan (1–7)", Scores: map[string]int{"1": 1, "3": 3, "5": 5, "7": 7}},
			{Key: "muscle", Label: "Massa otot (1–7)", Scores: map[string]int{"1": 1, "3": 3, "5": 5, "7": 7}},
		},
		Thresholds: []ScoreThreshold{
			{Min: 6, Max: 17, Label: "Malnutrisi berat (SGA C)", Status: "danger", Recommendation: "Intervensi gizi ginjal intensif."},
			{Min: 18, Max: 32, Label: "Malnutrisi ringan–sedang (SGA B)", Status: "warning", Recommendation: "Optimasi energi & protein sesuai stadium CKD/HD."},
			{Min: 33, Max: 42, Label: "Status gizi baik (SGA A)", Status: "normal", Recommendation: "Pertahankan & evaluasi rutin."},
		},
		References: []string{"CANUSA / Steiber AL et al. (2007) — 7-Point SGA for CKD"},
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
