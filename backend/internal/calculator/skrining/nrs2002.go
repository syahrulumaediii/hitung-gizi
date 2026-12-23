package skrining

import (
	"fmt"

	"hitung-gizi-api/internal/calculator"
)

// NRS2002 implements ESPEN Nutritional Risk Screening 2002 with 4 pre-screening questions,
// final screening (nutrition status + disease severity), and automatic +1 adjustment for age >= 70.
type NRS2002 struct{}

func NewNRS2002() *NRS2002 { return &NRS2002{} }
func (c *NRS2002) Slug() string { return "skrining-nrs2002" }

var nrsScoreMap = map[string]int{
	"normal":   0,
	"mild":     1,
	"moderate": 2,
	"severe":   3,
}

func (c *NRS2002) Validate(inputs map[string]any) error {
	if _, hasPre := inputs["pre_bmi"]; hasPre {
		age, err := calculator.GetFloat(inputs, "age_yr")
		if err != nil {
			return fmt.Errorf("umur (tahun) wajib diisi")
		}
		if err := calculator.ValidateRange("age_yr", age, 18, 120); err != nil {
			return err
		}
	}
	return nil
}

func (c *NRS2002) Calculate(inputs map[string]any) (calculator.CalcResult, error) {
	preBMI := calculator.GetOptionalString(inputs, "pre_bmi", "no")
	preWL := calculator.GetOptionalString(inputs, "pre_wl", "no")
	preIntake := calculator.GetOptionalString(inputs, "pre_intake", "no")
	preSevere := calculator.GetOptionalString(inputs, "pre_severe", "no")

	// Check if any pre-screening question is "yes" (or legacy direct call without pre_bmi)
	_, hasPre := inputs["pre_bmi"]
	anyYes := preBMI == "yes" || preWL == "yes" || preIntake == "yes" || preSevere == "yes"

	if hasPre && !anyYes {
		return calculator.CalcResult{
			Slug: c.Slug(),
			Summary: calculator.Summary{
				Headline: "Skrining Awal Negatif — Tidak Berisiko Malnutrisi",
				Status:   "normal",
			},
			HeroLabel: "Hasil NRS 2002",
			HeroSub:   "Skrining awal: semua pertanyaan Tidak",
			HeroValue: "Skor 0",
			Metrics: []calculator.Metric{
				{Key: "total_score", Label: "Total Skor", Value: 0, Interpretation: "Tidak berisiko malnutrisi"},
				{Key: "recommendation", Label: "Tindak Lanjut", Value: "Ulangi skrining setiap minggu selama rawat inap."},
			},
			Steps: []string{
				"Keempat pertanyaan skrining awal dijawab 'Tidak'.",
				"Tidak perlu skrining akhir; pasien di-rescreening tiap minggu.",
			},
			References: []string{"Kondrup J, dkk. Clin Nutr 2003;22(3):321–336 (ESPEN NRS 2002)"},
			CopyText:   "NRS 2002: Skrining awal negatif (Tidak berisiko malnutrisi, ulangi mingguan)",
		}, nil
	}

	nutKey := calculator.GetOptionalString(inputs, "nutrition_status", "normal")
	disKey := calculator.GetOptionalString(inputs, "disease_severity", "normal")
	nutPts := nrsScoreMap[nutKey]
	disPts := nrsScoreMap[disKey]

	agePts := 0
	ageYr, _ := calculator.GetOptionalFloat(inputs, "age_yr", 0)
	if ageYr >= 70 || calculator.GetOptionalString(inputs, "age_70_plus", "no") == "yes" {
		agePts = 1
	}

	total := nutPts + disPts + agePts
	label := "Tidak berisiko malnutrisi"
	status := "normal"
	rec := "Lakukan skrining ulang mingguan; siapkan rencana nutrisi bila akan operasi mayor."
	if total >= 3 {
		label = "Berisiko malnutrisi"
		status = "danger"
		rec = "Susun rencana asuhan gizi terstruktur (ADIME) segera."
	}

	return calculator.CalcResult{
		Slug: c.Slug(),
		Summary: calculator.Summary{
			Headline: fmt.Sprintf("Skor NRS 2002: %d — %s", total, label),
			Status:   status,
		},
		HeroLabel: "Total skor NRS 2002",
		HeroSub:   label,
		HeroValue: fmt.Sprintf("%d poin", total),
		Metrics: []calculator.Metric{
			{Key: "total_score", Label: "Total Skor", Value: total, Interpretation: label},
			{Key: "nutrition_pts", Label: "Gangguan Status Gizi", Value: nutPts, Unit: "poin"},
			{Key: "disease_pts", Label: "Keparahan Penyakit", Value: disPts, Unit: "poin"},
			{Key: "age_pts", Label: "Koreksi Usia (≥70 th)", Value: agePts, Unit: "poin"},
			{Key: "recommendation", Label: "Tindak Lanjut", Value: rec},
		},
		Steps: []string{
			fmt.Sprintf("Gangguan status gizi = %d poin", nutPts),
			fmt.Sprintf("Keparahan penyakit = %d poin", disPts),
			fmt.Sprintf("Usia %.0f tahun → koreksi usia = +%d poin", ageYr, agePts),
			fmt.Sprintf("Total skor = %d + %d + %d = %d (%s)", nutPts, disPts, agePts, total, label),
		},
		References: []string{"Kondrup J, dkk. Clin Nutr 2003;22(3):321–336 (ESPEN NRS 2002)"},
		CopyText:   fmt.Sprintf("NRS 2002: Skor %d (%s) — %s", total, label, rec),
	}, nil
}
