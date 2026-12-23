package antropometri

import (
	"fmt"
	"math"
	"time"

	"hitung-gizi-api/internal/calculator"
	"hitung-gizi-api/internal/data"
)

type StatusGiziBalita struct{}

func NewStatusGiziBalita() *StatusGiziBalita { return &StatusGiziBalita{} }
func (c *StatusGiziBalita) Slug() string     { return "sg-balita" }

func (c *StatusGiziBalita) Validate(inputs map[string]any) error {
	gender, err := calculator.GetString(inputs, "gender")
	if err != nil {
		return err
	}
	if gender != "male" && gender != "female" {
		return fmt.Errorf("gender must be 'male' or 'female'")
	}
	birthStr, err := calculator.GetString(inputs, "birth_date")
	if err != nil {
		return err
	}
	birth, err := time.Parse("2006-01-02", birthStr)
	if err != nil {
		return fmt.Errorf("birth_date harus berformat YYYY-MM-DD")
	}
	measStr := calculator.GetOptionalString(inputs, "measure_date", time.Now().Format("2006-01-02"))
	meas, err := time.Parse("2006-01-02", measStr)
	if err != nil {
		return fmt.Errorf("measure_date harus berformat YYYY-MM-DD")
	}
	if meas.Before(birth) {
		return fmt.Errorf("tanggal pengukuran tidak boleh sebelum tanggal lahir")
	}
	days := meas.Sub(birth).Hours() / 24.0
	if days > 1856 {
		return fmt.Errorf("usia %.0f hari (%.1f bulan) melebihi rentang Balita WHO 2006 (0–60 bulan)", days, days/30.4375)
	}
	w, err := calculator.GetFloat(inputs, "weight_kg")
	if err != nil {
		return err
	}
	if err := calculator.ValidateRange("weight_kg", w, 0.5, 45); err != nil {
		return err
	}
	h, err := calculator.GetFloat(inputs, "height_cm")
	if err != nil {
		return err
	}
	return calculator.ValidateRange("height_cm", h, 35, 130)
}

func (c *StatusGiziBalita) Calculate(inputs map[string]any) (calculator.CalcResult, error) {
	gender, _ := calculator.GetString(inputs, "gender")
	birthStr, _ := calculator.GetString(inputs, "birth_date")
	birth, _ := time.Parse("2006-01-02", birthStr)
	measStr := calculator.GetOptionalString(inputs, "measure_date", time.Now().Format("2006-01-02"))
	meas, _ := time.Parse("2006-01-02", measStr)
	weight, _ := calculator.GetFloat(inputs, "weight_kg")
	height, _ := calculator.GetFloat(inputs, "height_cm")
	pos := calculator.GetOptionalString(inputs, "measure_pos", "auto")
	gestWk, _ := calculator.GetOptionalFloat(inputs, "gest_age_wk", 40)
	headCirc, _ := calculator.GetOptionalFloat(inputs, "head_circ_cm", 0)
	lila, _ := calculator.GetOptionalFloat(inputs, "lila_cm", 0)

	rawDays := math.Round(meas.Sub(birth).Hours() / 24.0)
	usedDays := rawDays
	steps := []string{
		fmt.Sprintf("Usia kronologis: %.0f hari (%.1f bulan)", rawDays, rawDays/30.4375),
	}

	// Preterm age correction (<37 weeks): up to 24 mo (or 36 mo if <32 weeks)
	if gestWk > 20 && gestWk < 37 {
		limitDays := 730.0
		if gestWk < 32 {
			limitDays = 1095.0
		}
		if rawDays <= limitDays {
			corr := (40.0 - gestWk) * 7.0
			usedDays = math.Max(0, rawDays-corr)
			steps = append(steps, fmt.Sprintf("Koreksi prematur (%.0f mgg): −%.0f hari → usia koreksi %.0f hari (%.1f bulan)", gestWk, corr, usedDays, usedDays/30.4375))
		}
	}

	// Position adjustment per WHO 2006 (cut-off 731 days / 24 months)
	usedHeight := height
	isRecumbent := usedDays < 731
	if pos == "standing" && usedDays < 731 {
		usedHeight = height + 0.7
		steps = append(steps, fmt.Sprintf("Koreksi posisi (berdiri pada usia <24 bln): %.1f + 0.7 = %.1f cm", height, usedHeight))
	} else if pos == "recumbent" && usedDays >= 731 {
		usedHeight = height - 0.7
		steps = append(steps, fmt.Sprintf("Koreksi posisi (telentang pada usia ≥24 bln): %.1f − 0.7 = %.1f cm", height, usedHeight))
	}

	// 1. BB/U (WFA)
	wfaLMS, err := data.LookupLMS("wfa_0_5", gender, usedDays)
	if err != nil {
		return calculator.CalcResult{}, err
	}
	zWFA := calculator.Round(data.ComputeZScore(weight, wfaLMS, true), 2)
	catWFA, stWFA := classifyWFA(zWFA)

	// 2. PB/U or TB/U (LHFA)
	lhfaLMS, err := data.LookupLMS("lhfa_0_5", gender, usedDays)
	if err != nil {
		return calculator.CalcResult{}, err
	}
	zLHFA := calculator.Round(data.ComputeZScore(usedHeight, lhfaLMS, false), 2)
	catLHFA, stLHFA := classifyLHFA(zLHFA)
	lhLabel := "PB/U"
	if !isRecumbent {
		lhLabel = "TB/U"
	}

	// 3. BB/PB or BB/TB
	wflTable := "wfl_0_2"
	wflLabel := "BB/PB"
	if !isRecumbent {
		wflTable = "wfh_2_5"
		wflLabel = "BB/TB"
	}
	var metrics = []calculator.Metric{
		{Key: "wfa", Label: "BB/U", Value: fmt.Sprintf("%.2f SD", zWFA), Interpretation: catWFA},
		{Key: "lhfa", Label: lhLabel, Value: fmt.Sprintf("%.2f SD", zLHFA), Interpretation: catLHFA},
	}

	overallStatus := worstStatus(stWFA, stLHFA)
	headline := fmt.Sprintf("BB/U %.2f SD (%s) | %s %.2f SD (%s)", zWFA, catWFA, lhLabel, zLHFA, catLHFA)

	if wflLMS, err := data.LookupLMS(wflTable, gender, usedHeight); err == nil {
		zWFL := calculator.Round(data.ComputeZScore(weight, wflLMS, true), 2)
		catWFL, stWFL := classifyWFLH(zWFL)
		metrics = append(metrics, calculator.Metric{
			Key: "wflh", Label: wflLabel, Value: fmt.Sprintf("%.2f SD", zWFL), Interpretation: catWFL,
		})
		overallStatus = worstStatus(overallStatus, stWFL)
		headline = fmt.Sprintf("%s: %.2f SD — %s", wflLabel, zWFL, catWFL)
		steps = append(steps, fmt.Sprintf("%s = %.2f SD (%s)", wflLabel, zWFL, catWFL))
	} else {
		steps = append(steps, fmt.Sprintf("%s dilewati: %s", wflLabel, err.Error()))
	}

	// 4. IMT/U (BFA)
	hM := usedHeight / 100.0
	bmi := weight / (hM * hM)
	if bfaLMS, err := data.LookupLMS("bfa_0_5", gender, usedDays); err == nil {
		zBFA := calculator.Round(data.ComputeZScore(bmi, bfaLMS, true), 2)
		catBFA, stBFA := classifyWFLH(zBFA)
		metrics = append(metrics, calculator.Metric{
			Key: "bfa", Label: "IMT/U", Value: fmt.Sprintf("%.2f SD", zBFA), Interpretation: fmt.Sprintf("IMT %.1f · %s", bmi, catBFA),
		})
		overallStatus = worstStatus(overallStatus, stBFA)
		steps = append(steps, fmt.Sprintf("IMT = %.2f kg/m² → IMT/U = %.2f SD (%s)", bmi, zBFA, catBFA))
	}

	// Optional LK/U
	if headCirc > 0 {
		if hcLMS, err := data.LookupLMS("hcfa_0_5", gender, usedDays); err == nil {
			zHC := calculator.Round(data.ComputeZScore(headCirc, hcLMS, false), 2)
			metrics = append(metrics, calculator.Metric{
				Key: "hcfa", Label: "LK/U", Value: fmt.Sprintf("%.2f SD", zHC), Interpretation: classifySimpleSD(zHC, "Mikrosefali", "Normosefali", "Makrosefali"),
			})
		}
	}

	// Optional LiLA/U (≥91 days / 3 mo)
	if lila > 0 && usedDays >= 91 {
		if acLMS, err := data.LookupLMS("acfa_0_5", gender, usedDays); err == nil {
			zAC := calculator.Round(data.ComputeZScore(lila, acLMS, true), 2)
			metrics = append(metrics, calculator.Metric{
				Key: "acfa", Label: "LiLA/U", Value: fmt.Sprintf("%.2f SD", zAC),
			})
		}
	}

	return calculator.CalcResult{
		Slug: c.Slug(),
		Summary: calculator.Summary{
			Headline: headline,
			Status:   overallStatus,
		},
		Metrics: metrics,
		Steps:   steps,
		References: []string{
			"WHO Child Growth Standards (2006) — Official LMS Tables",
			"Permenkes RI No. 2 Tahun 2020 — Standar Antropometri Anak",
		},
		CopyText: fmt.Sprintf("Status Gizi Balita (%.1f bln): %s | BB/U %.2f SD | %s %.2f SD", usedDays/30.4375, headline, zWFA, lhLabel, zLHFA),
	}, nil
}

func classifyWFA(z float64) (string, string) {
	switch {
	case z < -3:
		return "BB sangat kurang", "danger"
	case z < -2:
		return "BB kurang", "warning"
	case z <= 1:
		return "BB normal", "normal"
	default:
		return "Risiko BB lebih", "warning"
	}
}

func classifyLHFA(z float64) (string, string) {
	switch {
	case z < -3:
		return "Sangat pendek (severely stunted)", "danger"
	case z < -2:
		return "Pendek (stunted)", "warning"
	case z <= 3:
		return "Normal", "normal"
	default:
		return "Tinggi", "info"
	}
}

func classifyWFLH(z float64) (string, string) {
	switch {
	case z < -3:
		return "Gizi buruk", "danger"
	case z < -2:
		return "Gizi kurang", "warning"
	case z <= 1:
		return "Gizi baik (normal)", "normal"
	case z <= 2:
		return "Berisiko gizi lebih", "warning"
	case z <= 3:
		return "Gizi lebih", "warning"
	default:
		return "Obesitas", "danger"
	}
}

func classifySimpleSD(z float64, low, mid, high string) string {
	if z < -2 {
		return low
	}
	if z > 2 {
		return high
	}
	return mid
}

func worstStatus(a, b string) string {
	rank := map[string]int{"normal": 0, "info": 1, "warning": 2, "danger": 3}
	if rank[b] > rank[a] {
		return b
	}
	return a
}
