package skrining

import (
	"fmt"

	"hitung-gizi-api/internal/calculator"
)

// PGSGAFull implements the full Patient-Generated Subjective Global Assessment
// (Boxes 1–4 + Worksheets 2–4 + Global Rating A/B/C).
type PGSGAFull struct{}

func NewPGSGAFull() *PGSGAFull { return &PGSGAFull{} }
func (c *PGSGAFull) Slug() string { return "asesmen-pg-sga" }

var pgsgaWS2Keys = map[string]bool{
	"cancer":    true,
	"aids":      true,
	"cachexia":  true,
	"open_wound": true,
	"trauma":    true,
	"age_gt65":  true,
}

var pgsga0to3Scores = map[string]int{
	"0": 0, "1": 1, "2": 2, "3": 3,
}

var pgsgaGlobalLabels = map[string]string{
	"A": "A: gizi baik",
	"B": "B: malnutrisi sedang / dicurigai",
	"C": "C: malnutrisi berat",
}

func (c *PGSGAFull) Validate(inputs map[string]any) error {
	// Validate Boxes 1–4 using the same rules as PG-SGA SF.
	if err := (&PGSGASF{}).Validate(inputs); err != nil {
		return err
	}

	for _, k := range []string{"ws3_fever", "ws3_fever_dur", "ws3_steroid", "ws4_physical"} {
		v, err := calculator.GetString(inputs, k)
		if err != nil {
			return err
		}
		if _, ok := pgsga0to3Scores[v]; !ok {
			return fmt.Errorf("invalid option %q for %s", v, k)
		}
	}

	gr, err := calculator.GetString(inputs, "global_rating")
	if err != nil {
		return err
	}
	if _, ok := pgsgaGlobalLabels[gr]; !ok {
		return fmt.Errorf("invalid global_rating %q", gr)
	}

	return nil
}

func (c *PGSGAFull) Calculate(inputs map[string]any) (calculator.CalcResult, error) {
	v1m, _ := calculator.GetString(inputs, "box1_1m")
	v6m, _ := calculator.GetString(inputs, "box1_6m")
	v2w, _ := calculator.GetString(inputs, "box1_2w")
	v4, _ := calculator.GetString(inputs, "box4_activity")

	s1m := pgsgaBox1PctScores[v1m]
	s6m := pgsgaBox1PctScores[v6m]
	sPct := s1m
	if s6m > sPct {
		sPct = s6m
	}
	box1 := sPct + pgsgaBox1_2wScores[v2w]

	box2 := 0
	for _, k := range extractCheckedKeys(inputs, "box2_intake") {
		if pts, ok := pgsgaBox2Scores[k]; ok && pts > box2 {
			box2 = pts
		}
	}

	box3 := 0
	for _, k := range extractCheckedKeys(inputs, "box3_symptoms") {
		if pts, ok := pgsgaBox3Scores[k]; ok {
			box3 += pts
		}
	}

	box4 := pgsgaBox4Scores[v4]
	sfTotal := box1 + box2 + box3 + box4

	ws2 := 0
	for _, k := range extractCheckedKeys(inputs, "ws2_disease") {
		if pgsgaWS2Keys[k] {
			ws2++
		}
	}

	fKey, _ := calculator.GetString(inputs, "ws3_fever")
	fdKey, _ := calculator.GetString(inputs, "ws3_fever_dur")
	stKey, _ := calculator.GetString(inputs, "ws3_steroid")
	ws3 := pgsga0to3Scores[fKey] + pgsga0to3Scores[fdKey] + pgsga0to3Scores[stKey]

	phKey, _ := calculator.GetString(inputs, "ws4_physical")
	ws4 := pgsga0to3Scores[phKey]

	total := sfTotal + ws2 + ws3 + ws4

	grKey, _ := calculator.GetString(inputs, "global_rating")
	grLabel := pgsgaGlobalLabels[grKey]

	steps := []string{
		fmt.Sprintf("Kotak 1–4 (Skor pasien): K1=%d + K2=%d + K3=%d + K4=%d = %d poin", box1, box2, box3, box4, sfTotal),
		fmt.Sprintf("Lembar 2 (Penyakit & usia) = %d poin", ws2),
		fmt.Sprintf("Lembar 3 (Stres metabolik: demam=%d + lama=%d + steroid=%d) = %d poin", pgsga0to3Scores[fKey], pgsga0to3Scores[fdKey], pgsga0to3Scores[stKey], ws3),
		fmt.Sprintf("Lembar 4 (Pemeriksaan fisik) = %d poin", ws4),
		fmt.Sprintf("Total Skor PG-SGA = %d poin · Penilaian global: %s", total, grLabel),
	}

	label, status, rec := "Belum perlu intervensi", "normal", "Re-asesmen rutin selama terapi."
	if total >= 9 {
		label, status, rec = "Kebutuhan intervensi kritis", "danger", "Intervensi gizi intensif, manajemen gejala segera & koordinasi tim medis."
	} else if total >= 4 {
		label, status, rec = "Intervensi ahli gizi", "warning", "Asuhan gizi terstruktur oleh ahli gizi/dietisien."
	} else if total >= 2 {
		label, status, rec = "Edukasi oleh ahli gizi", "info", "Edukasi pasien/keluarga & intervensi farmakologi gejala bila perlu."
	}

	return calculator.CalcResult{
		Slug: c.Slug(),
		Summary: calculator.Summary{
			Headline: fmt.Sprintf("Skor PG-SGA: %d (%s) — %s", total, grKey, label),
			Status:   status,
		},
		HeroLabel: "Total skor PG-SGA",
		HeroSub:   fmt.Sprintf("%s · %s", label, grLabel),
		HeroValue: fmt.Sprintf("%d poin", total),
		Metrics: []calculator.Metric{
			{Key: "total_score", Label: "Total Skor PG-SGA", Value: total, Unit: "poin", Interpretation: label},
			{Key: "global_rating", Label: "Kategori Global", Value: grLabel},
			{Key: "sf_score", Label: "Kotak 1–4", Value: sfTotal, Unit: "poin"},
			{Key: "ws2", Label: "Lembar 2 (Penyakit/Usia)", Value: ws2, Unit: "poin"},
			{Key: "ws3", Label: "Lembar 3 (Metabolik)", Value: ws3, Unit: "poin"},
			{Key: "ws4", Label: "Lembar 4 (Fisik)", Value: ws4, Unit: "poin"},
			{Key: "recommendation", Label: "Tindak Lanjut", Value: rec},
		},
		Steps:      steps,
		References: []string{"Ottery FD. Nutrition 1996;12(1 Suppl):S15–S19"},
		CopyText:   fmt.Sprintf("PG-SGA: Total %d poin (%s) — %s", total, grLabel, label),
	}, nil
}
