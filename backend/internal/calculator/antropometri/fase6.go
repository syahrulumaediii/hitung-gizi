package antropometri

import (
	"fmt"
	"math"

	"hitung-gizi-api/internal/calculator"
)

// LilaPersenLemak calculates % LILA and body fat % (Durnin-Womersley + Siri).
type LilaPersenLemak struct{}

func NewLilaPersenLemak() *LilaPersenLemak { return &LilaPersenLemak{} }
func (c *LilaPersenLemak) Slug() string    { return "lila-persen-lemak" }

func (c *LilaPersenLemak) Validate(inputs map[string]any) error {
	gender, err := calculator.GetString(inputs, "gender")
	if err != nil {
		return err
	}
	if gender != "male" && gender != "female" {
		return fmt.Errorf("gender must be 'male' or 'female'")
	}
	age, err := calculator.GetFloat(inputs, "age_yr")
	if err != nil {
		return err
	}
	if err := calculator.ValidateRange("age_yr", age, 17, 100); err != nil {
		return err
	}
	lila, err := calculator.GetFloat(inputs, "lila_cm")
	if err != nil {
		return err
	}
	return calculator.ValidateRange("lila_cm", lila, 10, 70)
}

func (c *LilaPersenLemak) Calculate(inputs map[string]any) (calculator.CalcResult, error) {
	gender, _ := calculator.GetString(inputs, "gender")
	age, _ := calculator.GetFloat(inputs, "age_yr")
	lila, _ := calculator.GetFloat(inputs, "lila_cm")

	// Standar rata-rata LILA dewasa (WHO/Frisancho referensi klinis umum Indonesia)
	stdLila := 29.3
	if gender == "female" {
		stdLila = 28.5
	}
	pctLila := calculator.Round((lila/stdLila)*100.0, 1)

	lilaLabel, status := classifyPercentLila(pctLila)
	metrics := []calculator.Metric{
		{Key: "lila_pct", Label: "% LILA", Value: pctLila, Unit: "%", Interpretation: lilaLabel},
		{Key: "lila_cm", Label: "LILA Aktual", Value: lila, Unit: "cm", Interpretation: fmt.Sprintf("Standar %.1f cm", stdLila)},
	}
	steps := []string{
		fmt.Sprintf("%% LILA = (%.1f / %.1f) × 100 = %.1f%% (%s)", lila, stdLila, pctLila, lilaLabel),
	}

	biceps, _ := calculator.GetOptionalFloat(inputs, "biceps_mm", 0)
	triceps, _ := calculator.GetOptionalFloat(inputs, "triceps_mm", 0)
	subscap, _ := calculator.GetOptionalFloat(inputs, "subscap_mm", 0)
	supra, _ := calculator.GetOptionalFloat(inputs, "suprailiac_mm", 0)
	sum4 := biceps + triceps + subscap + supra

	copyText := fmt.Sprintf("%%LILA: %.1f%% (%s)", pctLila, lilaLabel)
	if sum4 > 0 {
		cConst, mConst := durninWomersleyCoeff(gender, age)
		density := cConst - (mConst * math.Log10(sum4))
		bodyFat := calculator.Round(((4.95/density)-4.50)*100.0, 1)
		if bodyFat < 0 {
			bodyFat = 0
		}
		metrics = append(metrics, calculator.Metric{
			Key:   "body_fat_pct",
			Label: "% Lemak Tubuh",
			Value: bodyFat,
			Unit:  "%",
			Interpretation: "Durnin-Womersley + Siri",
		})
		steps = append(steps,
			fmt.Sprintf("Jumlah 4 lipatan = %.1f mm → Densitas tubuh = %.4f", sum4, density),
			fmt.Sprintf("%% Lemak (Siri) = (4.95 / %.4f − 4.50) × 100 = %.1f%%", density, bodyFat),
		)
		copyText += fmt.Sprintf(" | Lemak Tubuh: %.1f%%", bodyFat)
	}

	return calculator.CalcResult{
		Slug: c.Slug(),
		Summary: calculator.Summary{
			Headline: fmt.Sprintf("%%LILA %.1f%% — %s", pctLila, lilaLabel),
			Status:   status,
		},
		Metrics:    metrics,
		Steps:      steps,
		References: []string{"Durnin JV & Womersley J (1974)", "Siri WE (1956)", "Standar %LILA Klinis"},
		CopyText:   copyText,
	}, nil
}

func classifyPercentLila(pct float64) (string, string) {
	switch {
	case pct < 70:
		return "Gizi buruk", "danger"
	case pct < 85:
		return "Gizi kurang", "warning"
	case pct <= 110:
		return "Gizi baik / normal", "normal"
	default:
		return "Gizi lebih / obesitas", "warning"
	}
}

func durninWomersleyCoeff(gender string, age float64) (float64, float64) {
	if gender == "male" {
		switch {
		case age < 20:
			return 1.1620, 0.0630
		case age < 30:
			return 1.1631, 0.0632
		case age < 40:
			return 1.1422, 0.0544
		case age < 50:
			return 1.1620, 0.0700
		default:
			return 1.1715, 0.0779
		}
	}
	switch {
	case age < 20:
		return 1.1549, 0.0678
	case age < 30:
		return 1.1599, 0.0717
	case age < 40:
		return 1.1423, 0.0632
	case age < 50:
		return 1.1333, 0.0612
	default:
		return 1.1339, 0.0645
	}
}

// EstimasiBB estimates adult body weight using selectable published formulas.
type EstimasiBB struct{}

func NewEstimasiBB() *EstimasiBB { return &EstimasiBB{} }
func (c *EstimasiBB) Slug() string { return "estimasi-bb" }

func (c *EstimasiBB) Validate(inputs map[string]any) error {
	method := calculator.GetOptionalString(inputs, "method", "crandall")
	switch method {
	case "crandall", "cattermole", "mulyasari", "katherina":
	default:
		return fmt.Errorf("method must be one of: crandall, cattermole, mulyasari, katherina")
	}

	lila, err := calculator.GetFloat(inputs, "lila_cm")
	if err != nil {
		return err
	}
	if err := calculator.ValidateRange("lila_cm", lila, 10, 70); err != nil {
		return err
	}

	if method != "cattermole" {
		gender, err := calculator.GetString(inputs, "gender")
		if err != nil {
			return err
		}
		if gender != "male" && gender != "female" {
			return fmt.Errorf("gender must be 'male' or 'female'")
		}
	}

	if method == "crandall" {
		h, err := calculator.GetFloat(inputs, "height_cm")
		if err != nil {
			return err
		}
		if err := calculator.ValidateRange("height_cm", h, 100, 240); err != nil {
			return err
		}
	}

	if method == "katherina" {
		kh, err := calculator.GetFloat(inputs, "knee_height_cm")
		if err != nil {
			return err
		}
		if err := calculator.ValidateRange("knee_height_cm", kh, 30, 80); err != nil {
			return err
		}
	}

	return nil
}

func (c *EstimasiBB) Calculate(inputs map[string]any) (calculator.CalcResult, error) {
	method := calculator.GetOptionalString(inputs, "method", "crandall")
	gender := calculator.GetOptionalString(inputs, "gender", "male")
	lila, _ := calculator.GetFloat(inputs, "lila_cm")
	heightCm, _ := calculator.GetOptionalFloat(inputs, "height_cm", 0)
	kh, _ := calculator.GetOptionalFloat(inputs, "knee_height_cm", 0)

	var (
		est     float64
		formula string
		ref     string
		label   string
		metrics []calculator.Metric
	)

	switch method {
	case "cattermole":
		label = "Cattermole dkk. (2017)"
		est = (4.0 * lila) - 50.0
		formula = fmt.Sprintf("BB = (4 × %.1f) − 50 = %.1f kg", lila, est)
		ref = "Cattermole GN et al. (2017) — Mid-arm circumference weight estimation"
		metrics = []calculator.Metric{
			{Key: "lila_cm", Label: "LiLA", Value: lila, Unit: "cm"},
		}
	case "mulyasari":
		label = "Mulyasari & Purbowati (2018)"
		jk := 0.0
		if gender == "female" {
			jk = 1.0
		}
		est = (2.863 * lila) - (4.019 * jk) - 14.533
		formula = fmt.Sprintf("BB = (2.863 × %.1f) − (4.019 × %.0f) − 14.533 = %.1f kg", lila, jk, est)
		ref = "Mulyasari I & Purbowati (2018) — Jurnal Gizi Indonesia (R² = 0.84)"
		metrics = []calculator.Metric{
			{Key: "lila_cm", Label: "LiLA", Value: lila, Unit: "cm"},
		}
	case "katherina":
		label = "Katherina & Sudiarti (2020)"
		z := 2.0
		if gender == "female" {
			z = 1.0
		}
		est = (2.8 * lila) + (1.2 * kh) - (1.25 * z) - 75.1
		formula = fmt.Sprintf("BB = (2.8 × %.1f) + (1.2 × %.1f) − (1.25 × %.0f) − 75.1 = %.1f kg", lila, kh, z, est)
		ref = "Katherina & Sudiarti T (2020) — IJPHN (R² = 0.841)"
		metrics = []calculator.Metric{
			{Key: "lila_cm", Label: "LiLA", Value: lila, Unit: "cm"},
			{Key: "knee_height_cm", Label: "Tinggi Lutut", Value: kh, Unit: "cm"},
		}
	default: // crandall
		label = "Crandall dkk. (2009)"
		if gender == "male" {
			est = -93.2 + (3.29 * lila) + (0.43 * heightCm)
			formula = fmt.Sprintf("BB = −93.2 + (3.29 × %.1f) + (0.43 × %.1f) = %.1f kg", lila, heightCm, est)
		} else {
			est = -64.6 + (2.15 * lila) + (0.54 * heightCm)
			formula = fmt.Sprintf("BB = −64.6 + (2.15 × %.1f) + (0.54 × %.1f) = %.1f kg", lila, heightCm, est)
		}
		ref = "Crandall CS, Gardner S, Braude DA (2009) — Estimasi BB dari LiLA & Tinggi Badan"
		metrics = []calculator.Metric{
			{Key: "lila_cm", Label: "LiLA", Value: lila, Unit: "cm"},
			{Key: "height_cm", Label: "Tinggi Badan", Value: heightCm, Unit: "cm"},
		}
	}

	if est < 10 {
		return calculator.CalcResult{}, fmt.Errorf("hasil estimasi tidak realistis (%.1f kg), periksa kembali pengukuran", est)
	}
	estRounded := calculator.Round(est, 1)

	steps := []string{formula}
	warnings := []string{}
	status := "info"

	if method == "crandall" {
		warnings = append(warnings, "Dibuat khusus untuk pasien obesitas (berat ≥ 100 kg); pada pasien tidak obesitas hasilnya bisa meleset jauh.")
	} else if method == "cattermole" {
		warnings = append(warnings, "Rumus darurat, satu persamaan untuk laki-laki dan perempuan; penulisnya menyatakan perlu validasi klinis.")
	}

	if ageYr, err := calculator.GetOptionalFloat(inputs, "age_yr", 0); err == nil && ageYr > 0 {
		note, ok := checkEstimasiBBAgePop(method, ageYr)
		steps = append(steps, note)
		if !ok {
			status = "warning"
			warnings = append(warnings, note)
		}
	}

	// Build comparison table across all formulas computable with the provided inputs
	comp := buildEstimasiBBComparison(method, gender, lila, heightCm, kh)

	allMetrics := append([]calculator.Metric{
		{Key: "estimated_weight_kg", Label: "Estimasi BB", Value: estRounded, Unit: "kg", Interpretation: label},
	}, metrics...)

	return calculator.CalcResult{
		Slug: c.Slug(),
		Summary: calculator.Summary{
			Headline: fmt.Sprintf("Estimasi Berat Badan: %.1f kg", estRounded),
			Status:   status,
		},
		HeroLabel:  "Estimasi berat badan",
		HeroSub:    label,
		HeroValue:  fmt.Sprintf("%.1f kg", estRounded),
		Warnings:   warnings,
		Comparison: comp,
		Metrics:    allMetrics,
		Steps:      steps,
		References: []string{ref},
		CopyText:   fmt.Sprintf("Estimasi BB (%s): %.1f kg", label, estRounded),
	}, nil
}

func buildEstimasiBBComparison(selected, gender string, lila, heightCm, kh float64) *calculator.ComparisonTable {
	type cand struct {
		key, name, pop, badge, note string
		val                         float64
	}
	var cands []cand

	// Mulyasari & Purbowati (2018) — always computable with gender + LiLA
	jk := 0.0
	if gender == "female" {
		jk = 1.0
	}
	mVal := calculator.Round((2.863*lila)-(4.019*jk)-14.533, 1)
	if mVal >= 10 {
		cands = append(cands, cand{
			key:   "mulyasari",
			name:  "Mulyasari dan Purbowati (2018)",
			pop:   "Mahasiswa Indonesia 19–29 tahun (sebagian besar perempuan)",
			badge: "Indonesia",
			val:   mVal,
		})
	}

	// Crandall (2009) — requires height
	if heightCm > 0 {
		var cVal float64
		if gender == "male" {
			cVal = -93.2 + (3.29 * lila) + (0.43 * heightCm)
		} else {
			cVal = -64.6 + (2.15 * lila) + (0.54 * heightCm)
		}
		cVal = calculator.Round(cVal, 1)
		if cVal >= 10 {
			cands = append(cands, cand{
				key:  "crandall",
				name: "Crandall dkk. (2009)",
				pop:  "Dewasa Amerika Serikat dengan berat ≥ 100 kg (NHANES III)",
				val:  cVal,
			})
		}
	}

	// Katherina & Sudiarti (2020) — requires knee height
	if kh > 0 {
		z := 2.0
		if gender == "female" {
			z = 1.0
		}
		kVal := calculator.Round((2.8*lila)+(1.2*kh)-(1.25*z)-75.1, 1)
		if kVal >= 10 {
			cands = append(cands, cand{
				key:   "katherina",
				name:  "Katherina dan Sudiarti (2020)",
				pop:   "Dewasa Indonesia (berdasarkan LiLA & tinggi lutut)",
				badge: "Indonesia",
				val:   kVal,
			})
		}
	}

	// Cattermole (2017) — always computable with LiLA
	catVal := calculator.Round((4.0*lila)-50.0, 1)
	if catVal >= 10 {
		cands = append(cands, cand{
			key:  "cattermole",
			name: "Cattermole dkk. (2017)",
			pop:  "Remaja & dewasa Amerika Serikat 16–80 tahun (NHANES)",
			note: "Rumus darurat, satu persamaan untuk laki-laki dan perempuan; penulisnya menyatakan perlu validasi klinis.",
			val:  catVal,
		})
	}

	if len(cands) < 2 {
		return nil
	}

	minV, maxV := cands[0].val, cands[0].val
	rows := make([]calculator.ComparisonRow, 0, len(cands))
	for _, c := range cands {
		if c.val < minV {
			minV = c.val
		}
		if c.val > maxV {
			maxV = c.val
		}
		rows = append(rows, calculator.ComparisonRow{
			Name:       c.name,
			Population: c.pop,
			Badge:      c.badge,
			Note:       c.note,
			Result:     fmt.Sprintf("%.1f kg", c.val),
			IsSelected: c.key == selected,
		})
	}
	diff := calculator.Round(maxV-minV, 1)
	return &calculator.ComparisonTable{
		Title:   "Bandingkan rumus estimasi berat badan (data yang sama)",
		Summary: fmt.Sprintf("Hasil %d rumus berkisar %.1f–%.1f kg (selisih %.1f kg). Pilihan rumus lebih berpengaruh daripada ketelitian ukur; pilih rumus yang populasinya paling mirip dengan pasien.", len(rows), minV, maxV, diff),
		Rows:    rows,
	}
}

func checkEstimasiBBAgePop(method string, ageYr float64) (string, bool) {
	switch method {
	case "cattermole":
		if ageYr >= 11 && ageYr <= 80 {
			return fmt.Sprintf("Cek umur (%.0f thn): Sesuai populasi penelitian Cattermole (11–80 tahun).", ageYr), true
		}
		return fmt.Sprintf("Cek umur (%.0f thn): Di luar rentang populasi penelitian Cattermole (11–80 tahun).", ageYr), false
	case "mulyasari":
		if ageYr >= 19 && ageYr <= 29 {
			return fmt.Sprintf("Cek umur (%.0f thn): Sesuai populasi penelitian Mulyasari & Purbowati (19–29 tahun).", ageYr), true
		}
		return fmt.Sprintf("Cek umur (%.0f thn): Di luar rentang populasi penelitian Mulyasari & Purbowati (19–29 tahun).", ageYr), false
	default:
		if ageYr >= 18 {
			return fmt.Sprintf("Cek umur (%.0f thn): Sesuai populasi dewasa (≥18 tahun).", ageYr), true
		}
		return fmt.Sprintf("Cek umur (%.0f thn): Di luar populasi dewasa (≥18 tahun).", ageYr), false
	}
}

// StatusGiziIbuHamil evaluates pre-pregnancy BMI, LiLA KEK, and IOM (2009) weight gain target.
type StatusGiziIbuHamil struct{}

func NewStatusGiziIbuHamil() *StatusGiziIbuHamil { return &StatusGiziIbuHamil{} }
func (c *StatusGiziIbuHamil) Slug() string       { return "sg-ibu-hamil" }

func (c *StatusGiziIbuHamil) Validate(inputs map[string]any) error {
	for _, f := range []struct {
		key      string
		min, max float64
	}{
		{"pre_weight_kg", 25, 250},
		{"current_weight_kg", 25, 280},
		{"height_cm", 120, 220},
		{"gest_age_wk", 1, 44},
		{"lila_cm", 12, 60},
	} {
		v, err := calculator.GetFloat(inputs, f.key)
		if err != nil {
			return err
		}
		if err := calculator.ValidateRange(f.key, v, f.min, f.max); err != nil {
			return err
		}
	}
	return nil
}

func (c *StatusGiziIbuHamil) Calculate(inputs map[string]any) (calculator.CalcResult, error) {
	preW, _ := calculator.GetFloat(inputs, "pre_weight_kg")
	currW, _ := calculator.GetFloat(inputs, "current_weight_kg")
	hCm, _ := calculator.GetFloat(inputs, "height_cm")
	gaWk, _ := calculator.GetFloat(inputs, "gest_age_wk")
	lila, _ := calculator.GetFloat(inputs, "lila_cm")

	hM := hCm / 100.0
	preBMI := calculator.Round(preW/(hM*hM), 1)
	gainActual := calculator.Round(currW-preW, 1)

	bmiCat, minTot, maxTot, minWk, maxWk := iomPregnancyTarget(preBMI)
	kekLabel := "Normal (tidak KEK)"
	status := "normal"
	if lila < 23.5 {
		kekLabel = "Risiko KEK (LiLA <23.5 cm)"
		status = "danger"
	}

	var recMin, recMax float64
	if gaWk <= 13 {
		recMin = calculator.Round(0.5*(gaWk/13.0), 1)
		recMax = calculator.Round(2.0*(gaWk/13.0), 1)
	} else {
		wksAfter := gaWk - 13
		recMin = calculator.Round(0.5+(wksAfter*minWk), 1)
		recMax = calculator.Round(2.0+(wksAfter*maxWk), 1)
	}

	gainStatus := "Sesuai target IOM"
	if gainActual < recMin {
		gainStatus = "Kurang dari target IOM"
		if status == "normal" {
			status = "warning"
		}
	} else if gainActual > recMax {
		gainStatus = "Melebihi target IOM"
		if status == "normal" {
			status = "warning"
		}
	}

	return calculator.CalcResult{
		Slug: c.Slug(),
		Summary: calculator.Summary{
			Headline: fmt.Sprintf("IMT Pra-hamil %.1f (%s) — %s", preBMI, bmiCat, kekLabel),
			Status:   status,
		},
		Metrics: []calculator.Metric{
			{Key: "pre_bmi", Label: "IMT Pra-hamil", Value: preBMI, Unit: "kg/m²", Interpretation: bmiCat},
			{Key: "lila_status", Label: "Status LiLA", Value: lila, Unit: "cm", Interpretation: kekLabel},
			{Key: "gain_actual", Label: "Kenaikan BB Aktual", Value: gainActual, Unit: "kg", Interpretation: gainStatus},
			{Key: "gain_rec_now", Label: "Target s/d Minggu Ini", Value: fmt.Sprintf("%.1f–%.1f", recMin, recMax), Unit: "kg"},
			{Key: "gain_rec_total", Label: "Target Total Kehamilan", Value: fmt.Sprintf("%.1f–%.1f", minTot, maxTot), Unit: "kg"},
		},
		Steps: []string{
			fmt.Sprintf("IMT pra-hamil = %.1f / (%.2f²) = %.1f kg/m² (%s)", preW, hM, preBMI, bmiCat),
			fmt.Sprintf("Kenaikan BB aktual = %.1f − %.1f = %.1f kg (minggu ke-%.0f)", currW, preW, gainActual, gaWk),
			fmt.Sprintf("Target IOM pada minggu ke-%.0f: %.1f–%.1f kg (Total: %.1f–%.1f kg)", gaWk, recMin, recMax, minTot, maxTot),
		},
		References: []string{"IOM (2009) — Weight Gain During Pregnancy", "Kemenkes RI — Batas LiLA KEK <23.5 cm"},
		CopyText:   fmt.Sprintf("Bumil UK %.0f mgg | IMT pra-hamil: %.1f (%s) | LiLA: %.1f cm (%s) | Naik BB: %.1f kg (target %.1f–%.1f kg)", gaWk, preBMI, bmiCat, lila, kekLabel, gainActual, recMin, recMax),
	}, nil
}

func iomPregnancyTarget(bmi float64) (cat string, minTot, maxTot, minWk, maxWk float64) {
	switch {
	case bmi < 18.5:
		return "Kurus", 12.5, 18.0, 0.44, 0.58
	case bmi < 25.0:
		return "Normal", 11.5, 16.0, 0.35, 0.50
	case bmi < 30.0:
		return "Gemuk", 7.0, 11.5, 0.23, 0.33
	default:
		return "Obesitas", 5.0, 9.0, 0.17, 0.27
	}
}
