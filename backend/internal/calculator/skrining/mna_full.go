package skrining

import (
	"fmt"

	"hitung-gizi-api/internal/calculator"
)

// MNAFull implements the complete 18-item Mini Nutritional Assessment (0–30 points, including 0.5 increments).
type MNAFull struct{}

func NewMNAFull() *MNAFull { return &MNAFull{} }
func (c *MNAFull) Slug() string { return "skrining-mna" }

var mnaFullScores = map[string]map[string]float64{
	"a_food_intake":  {"severe": 0, "moderate": 1, "none": 2},
	"b_weight_loss":  {"gt_3": 0, "unk": 1, "1_3": 2, "none": 3},
	"c_mobility":     {"bed_chair": 0, "indoor": 1, "outdoor": 2},
	"d_stress_acute": {"yes": 0, "no": 2},
	"e_neuropsych":   {"severe": 0, "mild": 1, "none": 2},
	"f_bmi":          {"lt_19": 0, "19_21": 1, "21_23": 2, "gte_23": 3},
	"g_independent":  {"no": 0, "yes": 1},
	"h_meds_gt3":     {"yes": 0, "no": 1},
	"i_pressure":     {"yes": 0, "no": 1},
	"j_full_meals":   {"1": 0, "2": 1, "3": 2},
	"l_fruit_veg":    {"no": 0, "yes": 1},
	"m_fluid":        {"lt_3": 0, "3_5": 0.5, "gt_5": 1},
	"n_feeding":      {"assisted": 0, "self_diff": 1, "self": 2},
	"o_self_nutr":    {"malnourished": 0, "unsure": 1, "good": 2},
	"p_self_health":  {"worse": 0, "unk": 0.5, "same": 1, "better": 2},
	"q_lila":         {"lt_21": 0, "21_22": 0.5, "gt_22": 1},
	"r_calf":         {"lt_31": 0, "gte_31": 1},
}

var mnaFullOrder = []struct {
	key, label string
}{
	{"a_food_intake", "A. Asupan makan"},
	{"b_weight_loss", "B. Penurunan BB"},
	{"c_mobility", "C. Mobilitas"},
	{"d_stress_acute", "D. Stres psikologis / penyakit akut"},
	{"e_neuropsych", "E. Masalah neuropsikologis"},
	{"f_bmi", "F1. Indeks Massa Tubuh"},
	{"g_independent", "G. Hidup mandiri"},
	{"h_meds_gt3", "H. Obat >3 macam/hari"},
	{"i_pressure", "I. Luka tekan / kulit"},
	{"j_full_meals", "J. Makan lengkap/hari"},
	{"l_fruit_veg", "L. Buah atau sayur ≥2 porsi"},
	{"m_fluid", "M. Jumlah cairan/hari"},
	{"n_feeding", "N. Cara makan"},
	{"o_self_nutr", "O. Pandangan status gizi"},
	{"p_self_health", "P. Kesehatan dibanding sebaya"},
	{"q_lila", "Q. Lingkar lengan atas"},
	{"r_calf", "R. Lingkar betis"},
}

func (c *MNAFull) Validate(inputs map[string]any) error {
	for _, it := range mnaFullOrder {
		val, err := calculator.GetString(inputs, it.key)
		if err != nil {
			return err
		}
		if _, ok := mnaFullScores[it.key][val]; !ok {
			return fmt.Errorf("invalid option %q for %s", val, it.key)
		}
	}
	return nil
}

func (c *MNAFull) Calculate(inputs map[string]any) (calculator.CalcResult, error) {
	total := 0.0
	steps := make([]string, 0, len(mnaFullOrder)+2)

	for _, it := range mnaFullOrder {
		val, _ := calculator.GetString(inputs, it.key)
		pts := mnaFullScores[it.key][val]
		total += pts
		steps = append(steps, fmt.Sprintf("%s → %.1f poin", it.label, pts))
	}

	// K. Penanda asupan protein (checkboxes: 0–1 ya = 0; 2 ya = 0.5; 3 ya = 1.0)
	kCount := 0
	if arr, ok := inputs["k_protein"].([]any); ok {
		seen := map[string]bool{}
		for _, v := range arr {
			if s, ok := v.(string); ok && !seen[s] {
				seen[s] = true
				kCount++
			}
		}
	}
	kPts := 0.0
	if kCount == 2 {
		kPts = 0.5
	} else if kCount >= 3 {
		kPts = 1.0
	}
	total += kPts
	total = calculator.Round(total, 1)
	steps = append(steps, fmt.Sprintf("K. Penanda asupan protein (%d dicentang) → %.1f poin", kCount, kPts))
	steps = append(steps, fmt.Sprintf("Total Skor MNA = %.1f / 30", total))

	label, status, rec := "Status gizi normal", "normal", "Pertahankan pola makan seimbang & evaluasi berkala."
	if total < 17.0 {
		label, status, rec = "Malnutrisi", "danger", "Intervensi gizi intensif & monitoring ketat."
	} else if total < 24.0 {
		label, status, rec = "Berisiko malnutrisi", "warning", "Tingkatkan asupan energi-protein & evaluasi ulang."
	}

	return calculator.CalcResult{
		Slug: c.Slug(),
		Summary: calculator.Summary{
			Headline: fmt.Sprintf("Skor MNA: %.1f — %s", total, label),
			Status:   status,
		},
		HeroLabel: "Total skor MNA",
		HeroSub:   label,
		HeroValue: fmt.Sprintf("%.1f poin", total),
		Metrics: []calculator.Metric{
			{Key: "total_score", Label: "Total Skor", Value: total, Unit: "/ 30", Interpretation: label},
			{Key: "recommendation", Label: "Tindak Lanjut", Value: rec},
		},
		Steps:      steps,
		References: []string{"Guigoz Y, Vellas B. Mini Nutritional Assessment (MNA)"},
		CopyText:   fmt.Sprintf("MNA Full: Skor %.1f/30 (%s) — %s", total, label, rec),
	}, nil
}
