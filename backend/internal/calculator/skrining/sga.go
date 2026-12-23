package skrining

import (
	"fmt"

	"hitung-gizi-api/internal/calculator"
)

// SGA implements Subjective Global Assessment (Detsky AS et al., 1987)
// matching the 8 clinical domains + final subjective rating (A, B, C).
type SGA struct{}

func NewSGA() *SGA { return &SGA{} }
func (c *SGA) Slug() string { return "asesmen-sga" }

type sgaFieldSpec struct {
	key     string
	label   string
	options map[string]string
}

var sgaFields = []sgaFieldSpec{
	{
		key:   "weight_change",
		label: "Perubahan berat badan 6 bulan terakhir",
		options: map[string]string{
			"none":  "Tidak ada / turun < 5%",
			"5_10":  "Turun 5–10%",
			"gt_10": "Turun > 10%",
		},
	},
	{
		key:   "diet_intake",
		label: "Perubahan asupan makan",
		options: map[string]string{
			"none":       "Tidak ada",
			"suboptimal": "Padat kurang optimal",
			"liquid":     "Cair penuh / cair hipokalori",
			"fasting":    "Puasa / sangat sedikit",
		},
	},
	{
		key:   "gi_symptoms",
		label: "Gejala saluran cerna > 2 minggu",
		options: map[string]string{
			"none":    "Tidak ada",
			"present": "Ada",
		},
	},
	{
		key:   "functional_cap",
		label: "Kapasitas fungsional",
		options: map[string]string{
			"normal":     "Normal",
			"suboptimal": "Kurang optimal / rawat jalan",
			"bedridden":  "Di tempat tidur",
		},
	},
	{
		key:   "disease_stress",
		label: "Penyakit dan kebutuhan metabolik",
		options: map[string]string{
			"none":     "Tidak ada",
			"low":      "Rendah",
			"moderate": "Sedang",
			"high":     "Tinggi",
		},
	},
	{
		key:   "subcutaneous_fat",
		label: "Kehilangan lemak subkutan",
		options: map[string]string{
			"normal":   "Normal",
			"mild":     "Ringan",
			"moderate": "Sedang",
			"severe":   "Berat",
		},
	},
	{
		key:   "muscle_mass",
		label: "Kehilangan massa otot",
		options: map[string]string{
			"normal":   "Normal",
			"mild":     "Ringan",
			"moderate": "Sedang",
			"severe":   "Berat",
		},
	},
	{
		key:   "edema_ascites",
		label: "Edema / asites",
		options: map[string]string{
			"none":     "Tidak ada",
			"mild":     "Ringan",
			"moderate": "Sedang",
			"severe":   "Berat",
		},
	},
	{
		key:   "final_rating",
		label: "Penilaian akhir SGA",
		options: map[string]string{
			"A": "A: gizi baik",
			"B": "B: malnutrisi sedang / dicurigai",
			"C": "C: malnutrisi berat",
		},
	},
}

func (c *SGA) Validate(inputs map[string]any) error {
	for _, f := range sgaFields {
		val, err := calculator.GetString(inputs, f.key)
		if err != nil {
			return err
		}
		if _, ok := f.options[val]; !ok {
			return fmt.Errorf("invalid option %q for %s", val, f.key)
		}
	}
	return nil
}

func (c *SGA) Calculate(inputs map[string]any) (calculator.CalcResult, error) {
	steps := make([]string, 0, len(sgaFields))
	for _, f := range sgaFields {
		val, _ := calculator.GetString(inputs, f.key)
		steps = append(steps, fmt.Sprintf("%s: %s", f.label, f.options[val]))
	}

	rating, _ := calculator.GetString(inputs, "final_rating")

	heroVal := "SGA A"
	heroSub := "Gizi baik"
	status := "normal"
	rec := "Pertahankan asupan gizi seimbang dan lakukan evaluasi berkala."

	switch rating {
	case "B":
		heroVal = "SGA B"
		heroSub = "Malnutrisi sedang / dicurigai"
		status = "warning"
		rec = "Berikan dukungan/terapi gizi dan pantau respons klinis secara berkala."
	case "C":
		heroVal = "SGA C"
		heroSub = "Malnutrisi berat"
		status = "danger"
		rec = "Lakukan intervensi gizi agresif dan monitoring ketat."
	}

	return calculator.CalcResult{
		Slug: c.Slug(),
		Summary: calculator.Summary{
			Headline: fmt.Sprintf("%s — %s", heroVal, heroSub),
			Status:   status,
		},
		HeroLabel: "Penilaian akhir SGA",
		HeroSub:   heroSub,
		HeroValue: heroVal,
		Metrics: []calculator.Metric{
			{Key: "sga_rating", Label: "Kategori SGA", Value: heroVal, Interpretation: heroSub},
			{Key: "recommendation", Label: "Tindak Lanjut", Value: rec},
		},
		Steps:      steps,
		References: []string{"Detsky AS, dkk. JPEN 1987;11(1):8–13"},
		CopyText:   fmt.Sprintf("SGA: %s (%s) — %s", heroVal, heroSub, rec),
	}, nil
}
