package antropometri

import (
	"fmt"

	"hitung-gizi-api/internal/calculator"
)

// LilaPersenLemak evaluates KEK risk, BMI estimate from MUAC, and body fat % category.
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
	if err := calculator.ValidateRange("age_yr", age, 1, 120); err != nil {
		return err
	}
	lila, _ := calculator.GetOptionalFloat(inputs, "lila_cm", 0)
	bf, _ := calculator.GetOptionalFloat(inputs, "body_fat_pct", 0)
	if lila <= 0 && bf <= 0 {
		return fmt.Errorf("isi minimal Lingkar lengan atas (cm) atau Persen lemak tubuh (%%)")
	}
	if lila > 0 {
		if err := calculator.ValidateRange("lila_cm", lila, 10, 70); err != nil {
			return err
		}
	}
	if bf > 0 {
		if err := calculator.ValidateRange("body_fat_pct", bf, 2, 70); err != nil {
			return err
		}
	}
	return nil
}

func (c *LilaPersenLemak) Calculate(inputs map[string]any) (calculator.CalcResult, error) {
	gender, _ := calculator.GetString(inputs, "gender")
	age, _ := calculator.GetFloat(inputs, "age_yr")
	lila, _ := calculator.GetOptionalFloat(inputs, "lila_cm", 0)
	bf, _ := calculator.GetOptionalFloat(inputs, "body_fat_pct", 0)

	var (
		metrics  []calculator.Metric
		steps    []string
		warnings []string
		copyList []string
		status   = "normal"
		headline = "Hasil LILA & Persen Lemak Tubuh"
	)

	if lila > 0 {
		var bmiEst string
		switch {
		case lila < 23.5:
			bmiEst = "Perkiraan IMT < 20"
			status = "warning"
		case lila > 32.0:
			bmiEst = "Perkiraan IMT > 30"
			status = "warning"
		default:
			bmiEst = "Perkiraan IMT 20–30 (normal–berlebih)"
		}
		metrics = append(metrics, calculator.Metric{
			Key: "lila_cm", Label: "Lingkar lengan atas", Value: lila, Unit: "cm", Interpretation: bmiEst,
		})
		steps = append(steps, fmt.Sprintf("LiLA %.1f cm → %s", lila, bmiEst))
		copyList = append(copyList, fmt.Sprintf("LiLA: %.1f cm (%s)", lila, bmiEst))
		headline = fmt.Sprintf("LiLA %.1f cm — %s", lila, bmiEst)

		if gender == "female" && age >= 15 && age <= 49 {
			if lila < 23.5 {
				status = "danger"
				msg := "Berisiko KEK (perempuan usia subur 15–49 tahun dengan LiLA < 23,5 cm)"
				warnings = append(warnings, msg)
				metrics = append(metrics, calculator.Metric{
					Key: "kek_risk", Label: "Risiko KEK", Value: "Berisiko KEK", Interpretation: "LiLA < 23,5 cm",
				})
				steps = append(steps, msg)
				copyList = append(copyList, "Risiko KEK")
			} else {
				metrics = append(metrics, calculator.Metric{
					Key: "kek_risk", Label: "Risiko KEK", Value: "Tidak berisiko", Interpretation: "LiLA ≥ 23,5 cm",
				})
				steps = append(steps, "Perempuan usia subur dengan LiLA ≥ 23,5 cm → tidak berisiko KEK")
			}
		}
	}

	if bf > 0 {
		bfCat, bfSt := classifyBodyFatPct(gender, bf)
		metrics = append(metrics, calculator.Metric{
			Key: "body_fat_pct", Label: "Persen lemak tubuh", Value: bf, Unit: "%", Interpretation: bfCat,
		})
		steps = append(steps, fmt.Sprintf("Persen lemak %.1f%% (%s) → %s", bf, gender, bfCat))
		copyList = append(copyList, fmt.Sprintf("Lemak: %.1f%% (%s)", bf, bfCat))
		if lila <= 0 {
			headline = fmt.Sprintf("Lemak Tubuh %.1f%% — %s", bf, bfCat)
			status = bfSt
		} else if bfSt == "danger" {
			status = "danger"
		} else if bfSt == "warning" && status == "normal" {
			status = "warning"
		}
	}

	return calculator.CalcResult{
		Slug:     c.Slug(),
		Summary:  calculator.Summary{Headline: headline, Status: status},
		Warnings: warnings,
		Metrics:  metrics,
		Steps:    steps,
		References: []string{
			"Kementerian Kesehatan RI (batas LiLA KEK < 23,5 cm)",
			"Gallagher D, dkk. Am J Clin Nutr 2000;72(3):694–701",
		},
		CopyText: fmt.Sprintf("LILA & %s", joinCalcParts(copyList)),
	}, nil
}

func classifyBodyFatPct(gender string, bf float64) (string, string) {
	if gender == "female" {
		switch {
		case bf < 18:
			return "Di bawah normal", "warning"
		case bf < 28:
			return "Normal", "normal"
		case bf < 33:
			return "Berlebih", "warning"
		default:
			return "Obesitas", "danger"
		}
	}
	switch {
	case bf < 10:
		return "Di bawah normal", "warning"
	case bf < 20:
		return "Normal", "normal"
	case bf < 25:
		return "Berlebih", "warning"
	default:
		return "Obesitas", "danger"
	}
}

func joinCalcParts(parts []string) string {
	out := ""
	for i, p := range parts {
		if i > 0 {
			out += " | "
		}
		out += p
	}
	return out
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

// StatusGiziIbuHamil evaluates pre-pregnancy BMI, LiLA KEK, and IOM (2009) weight gain target (tunggal/ganda).
type StatusGiziIbuHamil struct{}

func NewStatusGiziIbuHamil() *StatusGiziIbuHamil { return &StatusGiziIbuHamil{} }
func (c *StatusGiziIbuHamil) Slug() string       { return "sg-ibu-hamil" }

func (c *StatusGiziIbuHamil) Validate(inputs map[string]any) error {
	hCm, err := calculator.GetFloat(inputs, "height_cm")
	if err != nil {
		return err
	}
	if err := calculator.ValidateRange("height_cm", hCm, 120, 220); err != nil {
		return err
	}
	preW, err := calculator.GetFloat(inputs, "pre_weight_kg")
	if err != nil {
		return err
	}
	if err := calculator.ValidateRange("pre_weight_kg", preW, 25, 250); err != nil {
		return err
	}
	for _, opt := range []struct {
		key      string
		min, max float64
	}{
		{"current_weight_kg", 25, 280},
		{"gest_age_wk", 1, 44},
		{"lila_cm", 12, 60},
	} {
		v, err := calculator.GetOptionalFloat(inputs, opt.key, 0)
		if err != nil {
			return err
		}
		if v > 0 {
			if err := calculator.ValidateRange(opt.key, v, opt.min, opt.max); err != nil {
				return err
			}
		}
	}
	fetus := calculator.GetOptionalString(inputs, "fetus_count", "tunggal")
	if fetus != "tunggal" && fetus != "ganda" {
		return fmt.Errorf("fetus_count must be 'tunggal' or 'ganda'")
	}
	return nil
}

func (c *StatusGiziIbuHamil) Calculate(inputs map[string]any) (calculator.CalcResult, error) {
	preW, _ := calculator.GetFloat(inputs, "pre_weight_kg")
	hCm, _ := calculator.GetFloat(inputs, "height_cm")
	currW, _ := calculator.GetOptionalFloat(inputs, "current_weight_kg", 0)
	gaWk, _ := calculator.GetOptionalFloat(inputs, "gest_age_wk", 0)
	lila, _ := calculator.GetOptionalFloat(inputs, "lila_cm", 0)
	fetus := calculator.GetOptionalString(inputs, "fetus_count", "tunggal")

	hM := hCm / 100.0
	preBMI := calculator.Round(preW/(hM*hM), 1)
	bmiCat, minTot, maxTot, minWk, maxWk := iomPregnancyTarget(preBMI, fetus)

	status := "normal"
	var warnings []string
	metrics := []calculator.Metric{
		{Key: "pre_bmi", Label: "IMT sebelum hamil", Value: preBMI, Unit: "kg/m²", Interpretation: bmiCat},
	}
	steps := []string{
		fmt.Sprintf("IMT sebelum hamil = %.1f / (%.2f²) = %.1f kg/m² (%s)", preW, hM, preBMI, bmiCat),
	}
	copyParts := []string{fmt.Sprintf("IMT pra-hamil: %.1f kg/m² (%s)", preBMI, bmiCat)}

	if minTot > 0 && maxTot > 0 {
		totStr := fmt.Sprintf("%.1f–%.1f", minTot, maxTot)
		metrics = append(metrics, calculator.Metric{
			Key: "gain_rec_total", Label: fmt.Sprintf("Rekomendasi total (%s)", fetus), Value: totStr, Unit: "kg",
		})
		steps = append(steps, fmt.Sprintf("Rekomendasi kenaikan BB total (%s): %s kg", fetus, totStr))
	} else {
		metrics = append(metrics, calculator.Metric{
			Key: "gain_rec_total", Label: fmt.Sprintf("Rekomendasi total (%s)", fetus), Value: "Tidak tersedia (IOM)", Interpretation: "Konsultasi dokter/dietisien",
		})
	}

	if gaWk > 0 {
		trimester := "T1 (≤13 minggu)"
		if gaWk >= 28 {
			trimester = "T3 (≥28 minggu)"
		} else if gaWk >= 14 {
			trimester = "T2 (14–27 minggu)"
		}
		steps = append(steps, fmt.Sprintf("Usia kehamilan %.0f minggu → %s", gaWk, trimester))

		if minTot > 0 && fetus == "tunggal" {
			var recMin, recMax float64
			if gaWk <= 13 {
				recMin = calculator.Round(0.5*(gaWk/13.0), 1)
				recMax = calculator.Round(2.0*(gaWk/13.0), 1)
			} else {
				wksAfter := gaWk - 13
				recMin = calculator.Round(0.5+(wksAfter*minWk), 1)
				recMax = calculator.Round(2.0+(wksAfter*maxWk), 1)
			}
			metrics = append(metrics, calculator.Metric{
				Key: "gain_rec_now", Label: fmt.Sprintf("Target s/d minggu %.0f", gaWk), Value: fmt.Sprintf("%.1f–%.1f", recMin, recMax), Unit: "kg", Interpretation: trimester,
			})
			if currW > 0 {
				gainActual := calculator.Round(currW-preW, 1)
				gainStatus := "Sesuai target IOM"
				if gainActual < recMin {
					gainStatus = "Kurang dari target IOM"
					status = "warning"
				} else if gainActual > recMax {
					gainStatus = "Melebihi target IOM"
					status = "warning"
				}
				metrics = append(metrics, calculator.Metric{
					Key: "gain_actual", Label: "Kenaikan BB aktual", Value: gainActual, Unit: "kg", Interpretation: gainStatus,
				})
				steps = append(steps, fmt.Sprintf("Kenaikan BB = %.1f − %.1f = %.1f kg (%s)", currW, preW, gainActual, gainStatus))
				copyParts = append(copyParts, fmt.Sprintf("Naik BB: %.1f kg (%s)", gainActual, gainStatus))
			}
		} else if currW > 0 {
			gainActual := calculator.Round(currW-preW, 1)
			metrics = append(metrics, calculator.Metric{
				Key: "gain_actual", Label: "Kenaikan BB aktual", Value: gainActual, Unit: "kg", Interpretation: trimester,
			})
			copyParts = append(copyParts, fmt.Sprintf("Naik BB: %.1f kg", gainActual))
		}
	} else if currW > 0 {
		gainActual := calculator.Round(currW-preW, 1)
		metrics = append(metrics, calculator.Metric{
			Key: "gain_actual", Label: "Kenaikan BB aktual", Value: gainActual, Unit: "kg",
		})
		steps = append(steps, fmt.Sprintf("Kenaikan BB = %.1f − %.1f = %.1f kg", currW, preW, gainActual))
		copyParts = append(copyParts, fmt.Sprintf("Naik BB: %.1f kg", gainActual))
	}

	if lila > 0 {
		kekLabel := "Normal (tidak KEK)"
		if lila < 23.5 {
			kekLabel = "Risiko KEK (LiLA < 23,5 cm)"
			status = "danger"
			warnings = append(warnings, "Risiko KEK terdeteksi (LiLA < 23,5 cm).")
		}
		metrics = append(metrics, calculator.Metric{
			Key: "lila_status", Label: "LiLA", Value: lila, Unit: "cm", Interpretation: kekLabel,
		})
		steps = append(steps, fmt.Sprintf("LiLA %.1f cm → %s", lila, kekLabel))
		copyParts = append(copyParts, fmt.Sprintf("LiLA: %.1f cm (%s)", lila, kekLabel))
	}

	return calculator.CalcResult{
		Slug: c.Slug(),
		Summary: calculator.Summary{
			Headline: fmt.Sprintf("IMT Pra-hamil %.1f kg/m² — %s", preBMI, bmiCat),
			Status:   status,
		},
		HeroLabel:  "IMT sebelum hamil",
		HeroSub:    fmt.Sprintf("Kategori %s · Janin %s", bmiCat, fetus),
		HeroValue:  fmt.Sprintf("%.1f kg/m²", preBMI),
		Warnings:   warnings,
		Metrics:    metrics,
		Steps:      steps,
		References: []string{"Institute of Medicine (IOM). Weight Gain During Pregnancy: Reexamining the Guidelines. 2009", "Kementerian Kesehatan RI (batas LiLA KEK < 23,5 cm)"},
		CopyText:   joinCalcParts(copyParts),
	}, nil
}

func iomPregnancyTarget(bmi float64, fetus string) (cat string, minTot, maxTot, minWk, maxWk float64) {
	if fetus == "ganda" {
		switch {
		case bmi < 18.5:
			return "Kurus", 0, 0, 0, 0
		case bmi < 25.0:
			return "Normal", 17.0, 25.0, 0, 0
		case bmi < 30.0:
			return "Gemuk", 14.0, 23.0, 0, 0
		default:
			return "Obesitas", 11.0, 19.0, 0, 0
		}
	}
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
