package skrining

import (
	"fmt"

	"hitung-gizi-api/internal/calculator"
)

// PGSGASF implements the Patient-Generated Subjective Global Assessment Short Form (Boxes 1–4).
type PGSGASF struct{}

func NewPGSGASF() *PGSGASF { return &PGSGASF{} }
func (c *PGSGASF) Slug() string { return "skrining-pg-sga-sf" }

var pgsgaBox1PctScores = map[string]int{
	"0": 0, "1": 1, "2": 2, "3": 3, "4": 4,
}

var pgsgaBox1_2wScores = map[string]int{
	"0": 0, "1": 1,
}

var pgsgaBox2Scores = map[string]int{
	"same":            0,
	"less":            1,
	"less_portion":    1,
	"little_solid":    2,
	"liquid_only":     3,
	"supplement_only": 3,
	"very_little":     4,
	"tube_iv":         0,
}

var pgsgaBox3Scores = map[string]int{
	"none":         0,
	"no_appetite":  3,
	"nausea":       1,
	"vomiting":     3,
	"constipation": 1,
	"diarrhea":     3,
	"mouth_sores":  2,
	"dry_mouth":    1,
	"taste_change": 1,
	"smell_bother": 1,
	"swallow_diff": 2,
	"early_satiety": 1,
	"pain":         3,
	"fatigue":      1,
	"other":        1,
}

var pgsgaBox4Scores = map[string]int{
	"0":  0,
	"1":  1,
	"2":  2,
	"3a": 3,
	"3b": 3,
}

func (c *PGSGASF) Validate(inputs map[string]any) error {
	v1m, err := calculator.GetString(inputs, "box1_1m")
	if err != nil {
		return err
	}
	if _, ok := pgsgaBox1PctScores[v1m]; !ok {
		return fmt.Errorf("invalid box1_1m %q", v1m)
	}

	v6m, err := calculator.GetString(inputs, "box1_6m")
	if err != nil {
		return err
	}
	if _, ok := pgsgaBox1PctScores[v6m]; !ok {
		return fmt.Errorf("invalid box1_6m %q", v6m)
	}

	v2w, err := calculator.GetString(inputs, "box1_2w")
	if err != nil {
		return err
	}
	if _, ok := pgsgaBox1_2wScores[v2w]; !ok {
		return fmt.Errorf("invalid box1_2w %q", v2w)
	}

	v4, err := calculator.GetString(inputs, "box4_activity")
	if err != nil {
		return err
	}
	if _, ok := pgsgaBox4Scores[v4]; !ok {
		return fmt.Errorf("invalid box4_activity %q", v4)
	}

	return nil
}

func extractCheckedKeys(inputs map[string]any, key string) []string {
	arr, ok := inputs[key].([]any)
	if !ok {
		return nil
	}
	seen := map[string]bool{}
	out := make([]string, 0, len(arr))
	for _, v := range arr {
		if s, ok := v.(string); ok && !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

func (c *PGSGASF) Calculate(inputs map[string]any) (calculator.CalcResult, error) {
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
	total := box1 + box2 + box3 + box4

	steps := []string{
		fmt.Sprintf("Kotak 1 (Penurunan BB): max(1 bln=%d, 6 bln=%d) + 2 mgg=%d → %d poin", s1m, s6m, pgsgaBox1_2wScores[v2w], box1),
		fmt.Sprintf("Kotak 2 (Asupan makan, skor tertinggi) → %d poin", box2),
		fmt.Sprintf("Kotak 3 (Gejala mengganggu makan, dijumlahkan) → %d poin", box3),
		fmt.Sprintf("Kotak 4 (Aktivitas & fungsi) → %d poin", box4),
		fmt.Sprintf("Total Skor PG-SGA SF (Kotak 1–4) = %d poin", total),
	}

	label, status, rec := "Belum perlu intervensi", "normal", "Lakukan skrining ulang secara rutin selama terapi."
	if total >= 9 {
		label, status, rec = "Kebutuhan intervensi kritis", "danger", "Perlu intervensi gizi intensif dan manajemen gejala segera."
	} else if total >= 4 {
		label, status, rec = "Intervensi ahli gizi", "warning", "Rujuk ke ahli gizi/dietisien untuk rencana terapi gizi."
	} else if total >= 2 {
		label, status, rec = "Edukasi oleh ahli gizi", "info", "Berikan edukasi pasien/keluarga dan manajemen gejala bila diperlukan."
	}

	return calculator.CalcResult{
		Slug: c.Slug(),
		Summary: calculator.Summary{
			Headline: fmt.Sprintf("Skor PG-SGA SF: %d — %s", total, label),
			Status:   status,
		},
		HeroLabel: "Total skor PG-SGA SF",
		HeroSub:   label,
		HeroValue: fmt.Sprintf("%d poin", total),
		Metrics: []calculator.Metric{
			{Key: "total_score", Label: "Total Skor (Kotak 1–4)", Value: total, Unit: "poin", Interpretation: label},
			{Key: "box1", Label: "Kotak 1 (BB)", Value: box1, Unit: "poin"},
			{Key: "box2", Label: "Kotak 2 (Asupan)", Value: box2, Unit: "poin"},
			{Key: "box3", Label: "Kotak 3 (Gejala)", Value: box3, Unit: "poin"},
			{Key: "box4", Label: "Kotak 4 (Aktivitas)", Value: box4, Unit: "poin"},
			{Key: "recommendation", Label: "Tindak Lanjut", Value: rec},
		},
		Steps:      steps,
		References: []string{"Ottery FD. Nutrition 1996;12(1 Suppl):S15–S19"},
		CopyText:   fmt.Sprintf("PG-SGA SF: Total %d poin (K1:%d K2:%d K3:%d K4:%d) — %s", total, box1, box2, box3, box4, label),
	}, nil
}
