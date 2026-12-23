package kebutuhan

import (
	"fmt"
	"math"

	"hitung-gizi-api/internal/calculator"
)

type KebutuhanGiziDewasa struct{}

func NewKebutuhanGiziDewasa() *KebutuhanGiziDewasa {
	return &KebutuhanGiziDewasa{}
}

func (c *KebutuhanGiziDewasa) Slug() string {
	return "keb-dewasa"
}

func (c *KebutuhanGiziDewasa) Validate(inputs map[string]any) error {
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
	if err := calculator.ValidateRange("age_yr", age, 18, 120); err != nil {
		return err
	}

	weight, err := calculator.GetFloat(inputs, "weight_kg")
	if err != nil {
		return err
	}
	if err := calculator.ValidateRange("weight_kg", weight, 20, 400); err != nil {
		return err
	}

	height, err := calculator.GetFloat(inputs, "height_cm")
	if err != nil {
		return err
	}
	if err := calculator.ValidateRange("height_cm", height, 100, 250); err != nil {
		return err
	}

	method := calculator.GetOptionalString(inputs, "method", "mifflin")
	switch method {
	case "mifflin", "harris_benedict", "katch_mcardle", "perkeni_dm", "pnpk_dm",
		"kdoqi", "penn_state", "ireton_jones", "kalorimetri", "per_kg":
	default:
		return fmt.Errorf("metode %q tidak dikenal", method)
	}

	switch method {
	case "katch_mcardle":
		bf, err := calculator.GetFloat(inputs, "body_fat_pct")
		if err != nil {
			return fmt.Errorf("persen lemak tubuh wajib diisi untuk Katch-McArdle")
		}
		if err := calculator.ValidateRange("body_fat_pct", bf, 2, 70); err != nil {
			return err
		}
	case "kdoqi":
		k, err := calculator.GetFloat(inputs, "kdoqi_kcal_per_kg")
		if err != nil {
			return fmt.Errorf("energi (kkal/kg) wajib diisi untuk KDOQI")
		}
		if err := calculator.ValidateRange("kdoqi_kcal_per_kg", k, 15, 50); err != nil {
			return err
		}
	case "penn_state":
		ve, err := calculator.GetFloat(inputs, "ve_l_min")
		if err != nil {
			return fmt.Errorf("ventilasi semenit (Ve) wajib diisi")
		}
		if err := calculator.ValidateRange("ve_l_min", ve, 1, 35); err != nil {
			return err
		}
		tmax, err := calculator.GetFloat(inputs, "tmax_c")
		if err != nil {
			return fmt.Errorf("suhu maksimal 24 jam wajib diisi")
		}
		if err := calculator.ValidateRange("tmax_c", tmax, 32, 43); err != nil {
			return err
		}
	case "kalorimetri":
		ree, err := calculator.GetFloat(inputs, "ree_kcal")
		if err != nil {
			return fmt.Errorf("hasil kalorimetri indirek wajib diisi")
		}
		if err := calculator.ValidateRange("ree_kcal", ree, 400, 6000); err != nil {
			return err
		}
	case "per_kg":
		k, err := calculator.GetFloat(inputs, "kcal_per_kg")
		if err != nil {
			return fmt.Errorf("energi (kkal/kg) wajib diisi")
		}
		if err := calculator.ValidateRange("kcal_per_kg", k, 10, 60); err != nil {
			return err
		}
	}

	fatPct, err := calculator.GetOptionalFloat(inputs, "fat_pct", 25)
	if err != nil {
		return err
	}
	return calculator.ValidateRange("fat_pct", fatPct, 10, 50)
}

func (c *KebutuhanGiziDewasa) Calculate(inputs map[string]any) (calculator.CalcResult, error) {
	gender, _ := calculator.GetString(inputs, "gender")
	age, _ := calculator.GetFloat(inputs, "age_yr")
	actualWeight, _ := calculator.GetFloat(inputs, "weight_kg")
	heightCm, _ := calculator.GetFloat(inputs, "height_cm")

	method := calculator.GetOptionalString(inputs, "method", "mifflin")
	weightMode := calculator.GetOptionalString(inputs, "weight_mode", "auto")
	af, _ := calculator.GetOptionalFloat(inputs, "activity_factor", 1.2)
	sf, _ := calculator.GetOptionalFloat(inputs, "stress_factor", 1.0)
	targetKcal, _ := calculator.GetOptionalFloat(inputs, "target_kcal", 0)
	proteinMode := calculator.GetOptionalString(inputs, "protein_mode", "auto")
	proteinVal, _ := calculator.GetOptionalFloat(inputs, "protein_value", 0)
	fatPct, _ := calculator.GetOptionalFloat(inputs, "fat_pct", 25)
	if fatPct <= 0 {
		fatPct = 25
	}
	fluidMode := calculator.GetOptionalString(inputs, "fluid_mode", "none")

	heightM := heightCm / 100.0
	bmi := actualWeight / (heightM * heightM)
	bbi := calculator.ModifiedBrocaBBI(gender, heightCm)
	adj := calculator.AdjustedBodyWeight(actualWeight, bbi)
	pctBBI := (actualWeight / bbi) * 100.0

	usedWeight, usedWeightLabel := selectAdultWeight(method, weightMode, actualWeight, bbi, adj, bmi, pctBBI)

	var (
		bmr        float64
		totalKcal  float64
		methodName string
		steps      = []string{
			fmt.Sprintf("IMT = %.1f kg/m² | BBI = %.1f kg (%.0f%% BBI) | BB dipakai: %s (%.1f kg)", bmi, bbi, pctBBI, usedWeightLabel, usedWeight),
		}
		autoProMode = "pct"
		autoProVal  = 15.0
	)

	switch method {
	case "harris_benedict":
		methodName = "Harris-Benedict (1919)"
		if gender == "male" {
			bmr = 66.5 + (13.75 * usedWeight) + (5.003 * heightCm) - (6.755 * age)
		} else {
			bmr = 655.1 + (9.563 * usedWeight) + (1.850 * heightCm) - (4.676 * age)
		}
		totalKcal = bmr*af*sf + targetKcal
		steps = append(steps,
			fmt.Sprintf("Basal (Harris-Benedict) = %.0f kkal", bmr),
			fmt.Sprintf("Energi = %.0f × FA(%.3f) × FS(%.1f) + (%.0f) = %.0f kkal", bmr, af, sf, targetKcal, totalKcal),
		)

	case "katch_mcardle":
		methodName = "Katch-McArdle"
		bfPct, _ := calculator.GetFloat(inputs, "body_fat_pct")
		lbm := usedWeight * (1.0 - bfPct/100.0)
		bmr = 370.0 + (21.6 * lbm)
		totalKcal = bmr*af*sf + targetKcal
		steps = append(steps,
			fmt.Sprintf("Massa bebas lemak = %.1f × (1 − %.1f%%) = %.1f kg", usedWeight, bfPct, lbm),
			fmt.Sprintf("Basal = 370 + (21.6 × %.1f) = %.0f kkal", lbm, bmr),
			fmt.Sprintf("Energi = %.0f × FA(%.3f) × FS(%.1f) + (%.0f) = %.0f kkal", bmr, af, sf, targetKcal, totalKcal),
		)

	case "perkeni_dm":
		methodName = "PERKENI 2024 (Diabetes Melitus)"
		rate := 30.0
		if gender == "female" {
			rate = 25.0
		}
		bmr = rate * usedWeight
		actPct, _ := calculator.GetOptionalFloat(inputs, "perkeni_act_pct", 0.10)
		stresPct, _ := calculator.GetOptionalFloat(inputs, "perkeni_stress_pct", 0.0)
		bbCorrMode := calculator.GetOptionalString(inputs, "perkeni_bb_corr", "auto")

		ageCorrPct := 0.0
		switch {
		case age >= 70:
			ageCorrPct = 0.20
		case age >= 60:
			ageCorrPct = 0.10
		case age >= 40:
			ageCorrPct = 0.05
		}

		bbCorrPct := 0.0
		if bbCorrMode == "auto" {
			switch {
			case pctBBI < 90:
				bbCorrPct = 0.20
			case pctBBI > 120:
				bbCorrPct = -0.30
			case pctBBI > 110:
				bbCorrPct = -0.20
			}
		} else {
			bbCorrPct, _ = calculator.GetOptionalFloat(inputs, "perkeni_bb_corr", 0)
		}

		totalKcal = bmr * (1.0 + actPct + stresPct - ageCorrPct + bbCorrPct)
		minFloor := 1200.0
		if gender == "female" {
			minFloor = 1000.0
		}
		if totalKcal < minFloor {
			totalKcal = minFloor
		}

		if calculator.GetOptionalString(inputs, "hemodialysis", "no") == "yes" {
			autoProMode, autoProVal = "g_per_kg", 1.2
		} else if calculator.GetOptionalString(inputs, "nephropathy", "no") == "yes" {
			autoProMode, autoProVal = "g_per_kg", 0.8
		} else {
			autoProMode, autoProVal = "pct", 15.0
		}

		steps = append(steps,
			fmt.Sprintf("Basal PERKENI = %.0f kkal/kg × %.1f kg = %.0f kkal", rate, usedWeight, bmr),
			fmt.Sprintf("Koreksi: +aktivitas(%.0f%%) +stres(%.0f%%) −usia(%.0f%%) ±BB(%.0f%%) → %.0f kkal (batas min %.0f)",
				actPct*100, stresPct*100, ageCorrPct*100, bbCorrPct*100, totalKcal, minFloor),
		)

	case "pnpk_dm":
		methodName = "PNPK DM 2026"
		subFormula := calculator.GetOptionalString(inputs, "pnpk_formula", "hb")
		wl := calculator.GetOptionalFloatOrZero(inputs, "pnpk_weight_loss")

		if subFormula == "praktis" {
			actRate, _ := calculator.GetOptionalFloat(inputs, "pnpk_act_praktis", 25)
			customKkg, _ := calculator.GetOptionalFloat(inputs, "pnpk_kcal_per_kg", 0)
			if customKkg > 0 {
				actRate = customKkg
			}
			bmr = actRate * usedWeight
			totalKcal = bmr + wl
			steps = append(steps, fmt.Sprintf("Rumus praktis PNPK: %.0f kkal/kg × %.1f kg = %.0f kkal", actRate, usedWeight, bmr))
		} else {
			if gender == "male" {
				bmr = 66.5 + (13.8 * usedWeight) + (5.0 * heightCm) - (6.8 * age)
			} else {
				bmr = 655.0 + (9.6 * usedWeight) + (1.8 * heightCm) - (4.7 * age)
			}
			pAF, _ := calculator.GetOptionalFloat(inputs, "pnpk_act_hb", 1.3)
			totalKcal = bmr*pAF*sf + wl
			steps = append(steps,
				fmt.Sprintf("Basal (Harris-Benedict PNPK) = %.0f kkal", bmr),
				fmt.Sprintf("Energi = %.0f × FA(%.1f) × FS(%.1f) = %.0f kkal", bmr, pAF, sf, bmr*pAF*sf),
			)
		}
		if wl < 0 {
			minFloor := 1500.0
			if gender == "female" {
				minFloor = 1200.0
			}
			if totalKcal < minFloor {
				totalKcal = minFloor
			}
			steps = append(steps, fmt.Sprintf("Program penurunan BB (%.0f kkal, batas bawah %.0f) → %.0f kkal", wl, minFloor, totalKcal))
		}

		if calculator.GetOptionalString(inputs, "hemodialysis", "no") == "yes" {
			autoProMode, autoProVal = "g_per_kg", 1.2
		} else if calculator.GetOptionalString(inputs, "nephropathy", "no") == "yes" {
			autoProMode, autoProVal = "g_per_kg", 0.8
		} else {
			autoProMode, autoProVal = "g_per_kg", 1.2
		}

	case "kdoqi":
		methodName = "KDOQI 2020 (Penyakit Ginjal Kronik)"
		kkg, _ := calculator.GetFloat(inputs, "kdoqi_kcal_per_kg")
		bmr = kkg * usedWeight
		totalKcal = bmr
		dialysis := calculator.GetOptionalString(inputs, "kdoqi_dialysis", "no") == "yes"
		hasDM := calculator.GetOptionalString(inputs, "kdoqi_dm", "no") == "yes"
		egfrCat := calculator.GetOptionalString(inputs, "kdoqi_egfr", "g3_g5")

		switch {
		case dialysis:
			autoProMode, autoProVal = "g_per_kg", 1.2
		case egfrCat == "g1_g2" || hasDM:
			autoProMode, autoProVal = "g_per_kg", 0.8
		default:
			autoProMode, autoProVal = "g_per_kg", 0.6
		}
		steps = append(steps, fmt.Sprintf("Energi KDOQI = %.0f kkal/kg × %.1f kg = %.0f kkal (protein otomatis %.1f g/kg)", kkg, usedWeight, totalKcal, autoProVal))

	case "penn_state":
		methodName = "Penn State (Ventilator)"
		ve, _ := calculator.GetFloat(inputs, "ve_l_min")
		tmax, _ := calculator.GetFloat(inputs, "tmax_c")
		var mifflin float64
		if gender == "male" {
			mifflin = (10 * usedWeight) + (6.25 * heightCm) - (5 * age) + 5
		} else {
			mifflin = (10 * usedWeight) + (6.25 * heightCm) - (5 * age) - 161
		}
		bmr = mifflin
		if age >= 60 && bmi >= 30 {
			totalKcal = (mifflin * 0.71) + (ve * 64.0) + (tmax * 85.0) - 3085.0
			steps = append(steps, fmt.Sprintf("Penn State 2010 (usia ≥60 & IMT ≥30): (%.0f×0.71) + (%.1f×64) + (%.1f×85) − 3085 = %.0f kkal", mifflin, ve, tmax, totalKcal))
		} else {
			totalKcal = (mifflin * 0.96) + (tmax * 167.0) + (ve * 31.0) - 6212.0
			steps = append(steps, fmt.Sprintf("Penn State 2003b: (%.0f×0.96) + (%.1f×167) + (%.1f×31) − 6212 = %.0f kkal", mifflin, tmax, ve, totalKcal))
		}
		autoProMode, autoProVal = "g_per_kg", 1.2

	case "ireton_jones":
		methodName = "Ireton-Jones"
		breathing := calculator.GetOptionalString(inputs, "ij_breathing", "spontan")
		if breathing == "ventilator" {
			sexVal := 0.0
			if gender == "male" {
				sexVal = 1.0
			}
			traumaVal := 0.0
			if calculator.GetOptionalString(inputs, "ij_trauma", "no") == "yes" {
				traumaVal = 1.0
			}
			burnVal := 0.0
			if calculator.GetOptionalString(inputs, "ij_burn", "no") == "yes" {
				burnVal = 1.0
			}
			totalKcal = 1784.0 - (11.0 * age) + (5.0 * usedWeight) + (244.0 * sexVal) + (239.0 * traumaVal) + (804.0 * burnVal)
			steps = append(steps, fmt.Sprintf("Ireton-Jones Ventilator = 1784 − (11×%.0f) + (5×%.1f) + (244×%.0f) + (239×%.0f) + (804×%.0f) = %.0f kkal", age, usedWeight, sexVal, traumaVal, burnVal, totalKcal))
		} else {
			ob := 0.0
			if bmi > 27 {
				ob = 1.0
			}
			totalKcal = 629.0 - (11.0 * age) + (25.0 * usedWeight) - (609.0 * ob)
			steps = append(steps, fmt.Sprintf("Ireton-Jones Napas Spontan (obesitas=%.0f) = 629 − (11×%.0f) + (25×%.1f) − (609×%.0f) = %.0f kkal", ob, age, usedWeight, ob, totalKcal))
		}
		bmr = totalKcal

	case "kalorimetri":
		methodName = "Kalorimetri indirek"
		ree, _ := calculator.GetFloat(inputs, "ree_kcal")
		icAF, _ := calculator.GetOptionalFloat(inputs, "ic_af", 1.0)
		if icAF <= 0 {
			icAF = 1.0
		}
		bmr = ree
		totalKcal = ree * icAF * sf
		steps = append(steps, fmt.Sprintf("Energi = %.0f × FA(%.2f) × FS(%.2f) = %.0f kkal", ree, icAF, sf, totalKcal))

	case "per_kg":
		methodName = "kkal/kg berat badan"
		kkg, _ := calculator.GetFloat(inputs, "kcal_per_kg")
		pAF, _ := calculator.GetOptionalFloat(inputs, "per_kg_af", 1.0)
		if pAF <= 0 {
			pAF = 1.0
		}
		pSF, _ := calculator.GetOptionalFloat(inputs, "per_kg_sf", 1.0)
		if pSF <= 0 {
			pSF = 1.0
		}
		bmr = kkg * usedWeight
		totalKcal = bmr * pAF * pSF
		steps = append(steps, fmt.Sprintf("Energi = %.0f kkal/kg × %.1f kg × FA(%.2f) × FS(%.2f) = %.0f kkal", kkg, usedWeight, pAF, pSF, totalKcal))

	default: // mifflin
		methodName = "Mifflin-St Jeor (1990)"
		if gender == "male" {
			bmr = (10 * usedWeight) + (6.25 * heightCm) - (5 * age) + 5
		} else {
			bmr = (10 * usedWeight) + (6.25 * heightCm) - (5 * age) - 161
		}
		totalKcal = bmr*af*sf + targetKcal
		steps = append(steps,
			fmt.Sprintf("Basal (Mifflin-St Jeor) = %.0f kkal", bmr),
			fmt.Sprintf("Energi = %.0f × FA(%.3f) × FS(%.1f) + (%.0f) = %.0f kkal", bmr, af, sf, targetKcal, totalKcal),
		)
	}

	totalEnergy := calculator.Round(totalKcal, 0)
	if totalEnergy < 600 {
		return calculator.CalcResult{}, fmt.Errorf("hasil energi terlalu rendah (%.0f kkal), periksa kembali input", totalEnergy)
	}

	// Protein
	effProMode := proteinMode
	effProVal := proteinVal
	if effProMode == "auto" {
		effProMode = autoProMode
		effProVal = autoProVal
	}
	var proteinG float64
	if effProMode == "pct" {
		if effProVal <= 0 {
			effProVal = 15
		}
		proteinG = calculator.Round((totalEnergy*(effProVal/100.0))/4.0, 1)
	} else {
		if effProVal <= 0 {
			effProVal = 1.0
		}
		proteinG = calculator.Round(effProVal*usedWeight, 1)
	}
	proteinPct := calculator.Round((proteinG*4.0*100.0)/totalEnergy, 1)

	fatG := calculator.Round((totalEnergy*(fatPct/100.0))/9.0, 1)
	carbKcal := math.Max(0, totalEnergy-(proteinG*4.0)-(fatG*9.0))
	carbG := calculator.Round(carbKcal/4.0, 1)
	carbPct := calculator.Round((carbG*4.0*100.0)/totalEnergy, 1)

	var fluidMl float64
	switch fluidMode {
	case "ml_per_kg":
		fluidMl = calculator.Round(30*usedWeight, 0)
	case "ml_per_kcal":
		fluidMl = calculator.Round(totalEnergy, 0)
	}

	metrics := []calculator.Metric{
		{Key: "bmr", Label: "Energi Basal", Value: calculator.Round(bmr, 0), Unit: "kkal", Interpretation: methodName},
		{Key: "energy", Label: "Total Energi", Value: totalEnergy, Unit: "kkal", Interpretation: fmt.Sprintf("BB: %s (%.1f kg)", usedWeightLabel, usedWeight)},
		{Key: "protein_g", Label: "Protein", Value: proteinG, Unit: "g", Interpretation: fmt.Sprintf("%.1f%% energi", proteinPct)},
		{Key: "fat_g", Label: "Lemak", Value: fatG, Unit: "g", Interpretation: fmt.Sprintf("%.1f%% energi", fatPct)},
		{Key: "carb_g", Label: "Karbohidrat", Value: carbG, Unit: "g", Interpretation: fmt.Sprintf("%.1f%% energi", carbPct)},
	}
	if fluidMode != "none" && fluidMl > 0 {
		metrics = append(metrics, calculator.Metric{
			Key:   "fluid_ml",
			Label: "Kebutuhan Cairan",
			Value: fluidMl,
			Unit:  "mL/hari",
		})
	}

	steps = append(steps,
		fmt.Sprintf("Protein = %.1f g (%.1f%%) | Lemak = %.1f g (%.1f%%) | KH = %.1f g (%.1f%%)", proteinG, proteinPct, fatG, fatPct, carbG, carbPct),
	)

	copyText := fmt.Sprintf("Energi (%s): %.0f kkal | P: %.1f g (%.1f%%) | L: %.1f g (%.1f%%) | KH: %.1f g (%.1f%%)",
		methodName, totalEnergy, proteinG, proteinPct, fatG, fatPct, carbG, carbPct)
	if fluidMode != "none" && fluidMl > 0 {
		copyText += fmt.Sprintf(" | Cairan: %.0f mL", fluidMl)
	}

	return calculator.CalcResult{
		Slug: c.Slug(),
		Summary: calculator.Summary{
			Headline: fmt.Sprintf("Kebutuhan Energi %.0f kkal/hari", totalEnergy),
			Status:   "info",
		},
		HeroLabel: "Kebutuhan energi dewasa",
		HeroSub:   fmt.Sprintf("%s · BB %s (%.1f kg)", methodName, usedWeightLabel, usedWeight),
		HeroValue: fmt.Sprintf("%.0f kkal", totalEnergy),
		Metrics:   metrics,
		Steps:     steps,
		References: []string{
			"Mifflin MD et al. (1990) & Harris JA, Benedict FG (1919)",
			"PERKENI (2024) & Kepmenkes RI No. HK.01.07/MENKES/302/2026 (PNPK DM)",
			"KDOQI (2020), Penn State (2004–2011), Ireton-Jones (1992/2002), IOM DRI (2005)",
		},
		CopyText: copyText,
	}, nil
}

func selectAdultWeight(method, mode string, actual, bbi, adj, bmi, pctBBI float64) (float64, string) {
	switch mode {
	case "actual":
		return actual, "Aktual"
	case "bbi":
		return bbi, "Ideal (BBI)"
	case "adjusted":
		return adj, "Adjusted"
	default:
		switch method {
		case "perkeni_dm":
			return bbi, "Ideal BBI (otomatis PERKENI)"
		case "pnpk_dm":
			if pctBBI < 90 {
				return actual, "Aktual (otomatis <90% BBI)"
			}
			return bbi, "Ideal BBI (otomatis PNPK)"
		case "penn_state", "ireton_jones":
			return actual, "Aktual (otomatis)"
		default:
			if bmi > 25.0 {
				return adj, "Adjusted (otomatis, IMT >25)"
			}
			return actual, "Aktual (otomatis)"
		}
	}
}
