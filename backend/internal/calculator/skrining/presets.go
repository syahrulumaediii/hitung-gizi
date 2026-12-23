package skrining

// NewMUST creates the Malnutrition Universal Screening Tool (MUST) calculator for adults.
func NewMUST() *QuestionnaireCalculator {
	return NewQuestionnaire(QuestionnaireConfig{
		Slug: "skrining-must",
		Name: "MUST",
		Questions: []QuestionItem{
			{
				Key:   "bmi_score",
				Label: "Skor IMT (kg/m²)",
				Scores: map[string]int{
					"gt_20":   0,
					"18_5_20": 1,
					"lt_18_5": 2,
				},
			},
			{
				Key:   "weight_loss_score",
				Label: "Penurunan berat badan 3–6 bulan terakhir",
				Scores: map[string]int{
					"lt_5":  0,
					"5_10":  1,
					"gt_10": 2,
				},
			},
			{
				Key:   "acute_effect",
				Label: "Penyakit akut & tidak ada asupan >5 hari",
				Scores: map[string]int{
					"no":  0,
					"yes": 2,
				},
			},
		},
		Thresholds: []ScoreThreshold{
			{Min: 0, Max: 0, Label: "Risiko rendah", Status: "normal", Recommendation: "Perawatan rutin, ulangi skrining berkala."},
			{Min: 1, Max: 1, Label: "Risiko sedang", Status: "warning", Recommendation: "Observasi asupan makan selama 3 hari."},
			{Min: 2, Max: 6, Label: "Risiko tinggi", Status: "danger", Recommendation: "Rujuk ke dietisien untuk rencana terapi gizi."},
		},
		References: []string{"BAPEN (2003) — Malnutrition Universal Screening Tool (MUST)"},
	})
}

// NewSTRONGkids creates the STRONGkids pediatric screening tool.
func NewSTRONGkids() *QuestionnaireCalculator {
	return NewQuestionnaire(QuestionnaireConfig{
		Slug: "skrining-strongkids",
		Name: "STRONGkids",
		Questions: []QuestionItem{
			{Key: "clinical_status", Label: "Tampak kurang gizi secara klinis", Scores: map[string]int{"no": 0, "yes": 1}},
			{Key: "high_risk_disease", Label: "Ada penyakit berisiko tinggi malnutrisi / bedah mayor", Scores: map[string]int{"no": 0, "yes": 2}},
			{Key: "intake_loss", Label: "Asupan makan turun / diare / muntah berlebihan", Scores: map[string]int{"no": 0, "yes": 1}},
			{Key: "weight_loss", Label: "Penurunan BB atau tidak naik BB pada bayi", Scores: map[string]int{"no": 0, "yes": 1}},
		},
		Thresholds: []ScoreThreshold{
			{Min: 0, Max: 0, Label: "Risiko rendah", Status: "normal", Recommendation: "Monitor berat badan rutin."},
			{Min: 1, Max: 3, Label: "Risiko sedang", Status: "warning", Recommendation: "Pertimbangkan intervensi gizi & evaluasi ulang 2 hari."},
			{Min: 4, Max: 5, Label: "Risiko tinggi", Status: "danger", Recommendation: "Konsultasi dietisien & dokter segera."},
		},
		References: []string{"Hulst JM et al. (2010) — STRONGkids Nutrition Screening Tool"},
	})
}

// NewSNAQ creates the Short Nutritional Assessment Questionnaire (SNAQ) for adults.
func NewSNAQ() *QuestionnaireCalculator {
	return NewQuestionnaire(QuestionnaireConfig{
		Slug: "skrining-snaq",
		Name: "SNAQ",
		Questions: []QuestionItem{
			{Key: "weight_loss", Label: "Penurunan BB tidak disengaja (>6 kg/6 bln atau >3 kg/1 bln)", Scores: map[string]int{"no": 0, "3kg_1mo": 2, "6kg_6mo": 3}},
			{Key: "appetite_loss", Label: "Nafsu makan menurun selama 1 bulan terakhir", Scores: map[string]int{"no": 0, "yes": 1}},
			{Key: "sip_feed", Label: "Menggunakan suplemen nutrisi cair / sonde 1 bulan terakhir", Scores: map[string]int{"no": 0, "yes": 1}},
		},
		Thresholds: []ScoreThreshold{
			{Min: 0, Max: 1, Label: "Tidak malnutrisi", Status: "normal", Recommendation: "Tidak memerlukan intervensi khusus."},
			{Min: 2, Max: 2, Label: "Malnutrisi sedang", Status: "warning", Recommendation: "Berikan intervensi nutrisi (energi & protein ekstra)."},
			{Min: 3, Max: 5, Label: "Malnutrisi berat", Status: "danger", Recommendation: "Intervensi gizi & rujuk ke dietisien segera."},
		},
		References: []string{"Kruizenga HM et al. (2005) — SNAQ Screening Tool"},
	})
}

// NewPNST creates the Pediatric Nutrition Screening Tool (PNST).
func NewPNST() *QuestionnaireCalculator {
	return NewQuestionnaire(QuestionnaireConfig{
		Slug: "skrining-pnst",
		Name: "PNST",
		Questions: []QuestionItem{
			{Key: "q1_loss", Label: "Apakah anak kehilangan BB tanpa sengaja?", Scores: map[string]int{"no": 0, "yes": 1}},
			{Key: "q2_gain", Label: "Apakah penambahan BB anak kurang dalam beberapa bulan terakhir?", Scores: map[string]int{"no": 0, "yes": 1}},
			{Key: "q3_intake", Label: "Apakah asupan makan/minum anak menurun?", Scores: map[string]int{"no": 0, "yes": 1}},
			{Key: "q4_thin", Label: "Apakah anak tampak kurus / kurang gizi secara fisik?", Scores: map[string]int{"no": 0, "yes": 1}},
		},
		Thresholds: []ScoreThreshold{
			{Min: 0, Max: 1, Label: "Tidak berisiko malnutrisi", Status: "normal", Recommendation: "Monitor pertumbuhan rutin."},
			{Min: 2, Max: 4, Label: "Berisiko malnutrisi", Status: "danger", Recommendation: "Rujuk ke dietisien untuk asesmen gizi lanjutan."},
		},
		References: []string{"White M et al. (2016) — Pediatric Nutrition Screening Tool (PNST)"},
	})
}
