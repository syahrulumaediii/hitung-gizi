package kebutuhan

import (
	"fmt"
	"math"

	"hitung-gizi-api/internal/calculator"
)

type KebutuhanBumilBusui struct{}

func NewKebutuhanBumilBusui() *KebutuhanBumilBusui { return &KebutuhanBumilBusui{} }
func (c *KebutuhanBumilBusui) Slug() string        { return "keb-bumil-busui" }

func (c *KebutuhanBumilBusui) Validate(inputs map[string]any) error {
	status := calculator.GetOptionalString(inputs, "status", "")
	if status == "" {
		// Legacy support for `phase`
		phase := calculator.GetOptionalString(inputs, "phase", "hamil_t1")
		switch phase {
		case "hamil_t1", "hamil_t2", "hamil_t3":
			status = "hamil"
		case "busui_0_6":
			status = "busui_0_6"
		case "busui_7_12":
			status = "busui_7_12"
		default:
			return fmt.Errorf("invalid status/phase")
		}
	}
	if status != "hamil" && status != "busui_0_6" && status != "busui_7_12" {
		return fmt.Errorf("status must be hamil, busui_0_6, or busui_7_12")
	}

	age, err := calculator.GetFloat(inputs, "age_yr")
	if err != nil {
		return err
	}
	if err := calculator.ValidateRange("age_yr", age, 15, 55); err != nil {
		return err
	}

	height, err := calculator.GetFloat(inputs, "height_cm")
	if err != nil {
		return err
	}
	if err := calculator.ValidateRange("height_cm", height, 120, 210); err != nil {
		return err
	}

	if status == "hamil" {
		// Allow legacy callers passing weight_kg instead of pre_weight_kg
		preW, _ := calculator.GetOptionalFloat(inputs, "pre_weight_kg", 0)
		currW, _ := calculator.GetOptionalFloat(inputs, "weight_kg", 0)
		if preW <= 0 && currW <= 0 {
			return fmt.Errorf("berat badan sebelum hamil wajib diisi")
		}
		if preW > 0 {
			if err := calculator.ValidateRange("pre_weight_kg", preW, 25, 250); err != nil {
				return err
			}
		}
		if _, hasPhase := inputs["phase"]; !hasPhase {
			ga, err := calculator.GetFloat(inputs, "gest_age_wk")
			if err != nil {
				return fmt.Errorf("usia kehamilan (minggu) wajib diisi")
			}
			if err := calculator.ValidateRange("gest_age_wk", ga, 1, 44); err != nil {
				return err
			}
		}
	} else {
		w, err := calculator.GetFloat(inputs, "weight_kg")
		if err != nil {
			return err
		}
		if err := calculator.ValidateRange("weight_kg", w, 25, 250); err != nil {
			return err
		}
	}

	method := calculator.GetOptionalString(inputs, "method", "mifflin")
	switch method {
	case "mifflin", "harris_benedict", "perkeni_dm", "pnpk_dm", "per_kg":
	default:
		return fmt.Errorf("metode %q tidak dikenal", method)
	}
	if method == "per_kg" {
		k, err := calculator.GetFloat(inputs, "kcal_per_kg")
		if err != nil {
			return fmt.Errorf("energi (kkal/kg) wajib diisi")
		}
		if err := calculator.ValidateRange("kcal_per_kg", k, 10, 60); err != nil {
			return err
		}
	}
	return nil
}

func (c *KebutuhanBumilBusui) Calculate(inputs map[string]any) (calculator.CalcResult, error) {
	status := calculator.GetOptionalString(inputs, "status", "")
	phase := calculator.GetOptionalString(inputs, "phase", "hamil_t1")
	if status == "" {
		switch phase {
		case "busui_0_6":
			status = "busui_0_6"
		case "busui_7_12":
			status = "busui_7_12"
		default:
			status = "hamil"
		}
	}

	age, _ := calculator.GetFloat(inputs, "age_yr")
	heightCm, _ := calculator.GetFloat(inputs, "height_cm")
	currW, _ := calculator.GetOptionalFloat(inputs, "weight_kg", 0)
	preW, _ := calculator.GetOptionalFloat(inputs, "pre_weight_kg", 0)
	gaWk, _ := calculator.GetOptionalFloat(inputs, "gest_age_wk", 0)

	// Base weight: Hamil -> pre_weight_kg (fallback weight_kg); Menyusui -> weight_kg
	baseWeight := currW
	if status == "hamil" && preW > 0 {
		baseWeight = preW
	}
	if baseWeight <= 0 {
		baseWeight = preW
	}

	method := calculator.GetOptionalString(inputs, "method", "mifflin")
	af, _ := calculator.GetOptionalFloat(inputs, "activity_factor", 1.2)
	sf, _ := calculator.GetOptionalFloat(inputs, "stress_factor", 1.0)
	targetKcal, _ := calculator.GetOptionalFloat(inputs, "target_kcal", 0)
	proteinMode := calculator.GetOptionalString(inputs, "protein_mode", "auto")
	proteinVal, _ := calculator.GetOptionalFloat(inputs, "protein_value", 0)
	fatPct, _ := calculator.GetOptionalFloat(inputs, "fat_pct", 25)
	if fatPct <= 0 {
		fatPct = 25
	}

	bbi := calculator.ModifiedBrocaBBI("female", heightCm)
	pctBBI := (baseWeight / bbi) * 100.0

	var (
		baseEnergy  float64
		methodName  string
		steps       []string
		autoProMode = "g_per_kg"
		autoProVal  = 0.8
	)

	switch method {
	case "harris_benedict":
		methodName = "Harris-Benedict"
		bmr := 655.1 + (9.563 * baseWeight) + (1.850 * heightCm) - (4.676 * age)
		baseEnergy = bmr*af*sf + targetKcal
		steps = append(steps, fmt.Sprintf("Basal (Harris-Benedict) = %.0f kkal → × FA(%.3f) × FS(%.1f) + (%.0f) = %.0f kkal", bmr, af, sf, targetKcal, baseEnergy))

	case "perkeni_dm":
		methodName = "PERKENI (diabetes melitus)"
		usedW := bbi
		bmr := 25.0 * usedW
		actPct, _ := calculator.GetOptionalFloat(inputs, "perkeni_act_pct", 0.10)
		stresPct, _ := calculator.GetOptionalFloat(inputs, "perkeni_stress_pct", 0)
		bbCorrMode := calculator.GetOptionalString(inputs, "perkeni_bb_corr", "auto")

		ageCorrPct := 0.0
		if age >= 40 {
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
		baseEnergy = bmr * (1.0 + actPct + stresPct - ageCorrPct + bbCorrPct)
		if baseEnergy < 1000 {
			baseEnergy = 1000
		}
		if calculator.GetOptionalString(inputs, "hemodialysis", "no") == "yes" {
			autoProVal = 1.2
		} else if calculator.GetOptionalString(inputs, "nephropathy", "no") == "yes" {
			autoProVal = 0.8
		} else {
			autoProMode, autoProVal = "pct", 15.0
		}
		steps = append(steps, fmt.Sprintf("PERKENI (BBI %.1f kg): %.0f kkal", usedW, baseEnergy))

	case "pnpk_dm":
		methodName = "PNPK DM 2026"
		usedW := bbi
		if pctBBI < 90 {
			usedW = baseWeight
		}
		subFormula := calculator.GetOptionalString(inputs, "pnpk_formula", "hb")
		wl := calculator.GetOptionalFloatOrZero(inputs, "pnpk_weight_loss")
		if subFormula == "praktis" {
			actRate, _ := calculator.GetOptionalFloat(inputs, "pnpk_act_praktis", 25)
			customKkg, _ := calculator.GetOptionalFloat(inputs, "pnpk_kcal_per_kg", 0)
			if customKkg > 0 {
				actRate = customKkg
			}
			baseEnergy = actRate*usedW + wl
		} else {
			bmr := 655.0 + (9.6 * usedW) + (1.8 * heightCm) - (4.7 * age)
			pAF, _ := calculator.GetOptionalFloat(inputs, "pnpk_act_hb", 1.3)
			baseEnergy = bmr*pAF*sf + wl
		}
		if wl < 0 && baseEnergy < 1200 {
			baseEnergy = 1200
		}
		if calculator.GetOptionalString(inputs, "hemodialysis", "no") == "yes" {
			autoProVal = 1.2
		} else if calculator.GetOptionalString(inputs, "nephropathy", "no") == "yes" {
			autoProVal = 0.8
		} else {
			autoProVal = 1.2
		}
		steps = append(steps, fmt.Sprintf("PNPK DM 2026 (BB %.1f kg): %.0f kkal", usedW, baseEnergy))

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
		baseEnergy = kkg * baseWeight * pAF * pSF
		steps = append(steps, fmt.Sprintf("Energi dasar = %.0f kkal/kg × %.1f kg × FA(%.2f) × FS(%.2f) = %.0f kkal", kkg, baseWeight, pAF, pSF, baseEnergy))

	default: // mifflin
		methodName = "Mifflin-St Jeor"
		bmr := (10 * baseWeight) + (6.25 * heightCm) - (5 * age) - 161
		baseEnergy = bmr*af*sf + targetKcal
		steps = append(steps, fmt.Sprintf("Basal (Mifflin-St Jeor, BB %.1f kg) = %.0f kkal → × FA(%.3f) × FS(%.1f) + (%.0f) = %.0f kkal", baseWeight, bmr, af, sf, targetKcal, baseEnergy))
	}

	// AKG 2019 additions per trimester / lactation phase
	var (
		phaseLabel string
		addKcal    float64
		addPro     float64
		addFat     float64
		addCarb    float64
	)
	if status == "busui_0_6" {
		phaseLabel, addKcal, addPro, addFat, addCarb = "Menyusui 0–6 bulan", 330, 20, 2.2, 45
	} else if status == "busui_7_12" {
		phaseLabel, addKcal, addPro, addFat, addCarb = "Menyusui 7–12 bulan", 400, 15, 2.2, 55
	} else {
		// Hamil: determine trimester from gest_age_wk (or legacy phase)
		trimester := 1
		if gaWk >= 28 || (gaWk == 0 && phase == "hamil_t3") {
			trimester = 3
		} else if gaWk >= 14 || (gaWk == 0 && phase == "hamil_t2") {
			trimester = 2
		}
		switch trimester {
		case 1:
			phaseLabel, addKcal, addPro, addFat, addCarb = "Hamil Trimester 1", 180, 1, 2.3, 25
		case 2:
			phaseLabel, addKcal, addPro, addFat, addCarb = "Hamil Trimester 2", 300, 10, 2.3, 40
		default:
			phaseLabel, addKcal, addPro, addFat, addCarb = "Hamil Trimester 3", 300, 30, 2.3, 40
		}
	}

	baseEnergy = calculator.Round(baseEnergy, 0)
	totalEnergy := calculator.Round(baseEnergy+addKcal, 0)

	// Base macros + AKG additions
	var basePro float64
	switch proteinMode {
	case "pct":
		pct := proteinVal
		if pct <= 0 {
			pct = 15
		}
		basePro = (baseEnergy * (pct / 100.0)) / 4.0
	case "g_per_kg":
		gkg := proteinVal
		if gkg <= 0 {
			gkg = 1.0
		}
		basePro = gkg * baseWeight
	default:
		if autoProMode == "pct" {
			basePro = (baseEnergy * (autoProVal / 100.0)) / 4.0
		} else {
			basePro = autoProVal * baseWeight
		}
	}

	totalPro := calculator.Round(basePro+addPro, 1)
	baseFat := (baseEnergy * (fatPct / 100.0)) / 9.0
	totalFat := calculator.Round(baseFat+addFat, 1)
	baseCarb := math.Max(0, (baseEnergy-(basePro*4.0)-(baseFat*9.0))/4.0)
	totalCarb := calculator.Round(baseCarb+addCarb, 1)

	steps = append(steps,
		fmt.Sprintf("Tambahan AKG 2019 (%s): +%.0f kkal, +%.0f g protein, +%.1f g lemak, +%.0f g KH", phaseLabel, addKcal, addPro, addFat, addCarb),
		fmt.Sprintf("Total: %.0f kkal | P %.1f g | L %.1f g | KH %.1f g", totalEnergy, totalPro, totalFat, totalCarb),
	)

	return calculator.CalcResult{
		Slug: c.Slug(),
		Summary: calculator.Summary{
			Headline: fmt.Sprintf("Kebutuhan %s: %.0f kkal/hari", phaseLabel, totalEnergy),
			Status:   "info",
		},
		HeroLabel: fmt.Sprintf("Kebutuhan %s", phaseLabel),
		HeroSub:   fmt.Sprintf("%s · Dasar %.0f + AKG %.0f kkal", methodName, baseEnergy, addKcal),
		HeroValue: fmt.Sprintf("%.0f kkal", totalEnergy),
		Metrics: []calculator.Metric{
			{Key: "energy", Label: "Total Energi", Value: totalEnergy, Unit: "kkal", Interpretation: fmt.Sprintf("Dasar %.0f + %.0f", baseEnergy, addKcal)},
			{Key: "protein_g", Label: "Protein", Value: totalPro, Unit: "g", Interpretation: fmt.Sprintf("Dasar %.1f + %.0f g", calculator.Round(basePro, 1), addPro)},
			{Key: "fat_g", Label: "Lemak", Value: totalFat, Unit: "g", Interpretation: fmt.Sprintf("Dasar %.1f + %.1f g", calculator.Round(baseFat, 1), addFat)},
			{Key: "carb_g", Label: "Karbohidrat", Value: totalCarb, Unit: "g", Interpretation: fmt.Sprintf("Dasar %.1f + %.0f g", calculator.Round(baseCarb, 1), addCarb)},
		},
		Steps: steps,
		References: []string{
			"Permenkes RI No. 28 Tahun 2019 tentang Angka Kecukupan Gizi",
			"Mifflin MD, dkk. Am J Clin Nutr 1990;51(2):241–247",
			"PERKENI 2024 & PNPK DM 2026",
		},
		CopyText: fmt.Sprintf("Kebutuhan %s (%s): %.0f kkal | P %.1f g | L %.1f g | KH %.1f g", phaseLabel, methodName, totalEnergy, totalPro, totalFat, totalCarb),
	}, nil
}
