package kebutuhan

import (
	"fmt"
	"math"
	"time"

	"hitung-gizi-api/internal/calculator"
	"hitung-gizi-api/internal/data"
)

type KebutuhanAnakRemaja struct{}

func NewKebutuhanAnakRemaja() *KebutuhanAnakRemaja { return &KebutuhanAnakRemaja{} }
func (c *KebutuhanAnakRemaja) Slug() string        { return "keb-anak-remaja" }

func lookupAKGAnakRemaja(gender, group string) (akgEntry, bool) {
	switch group {
	case "4_6_thn":
		return akgEntry{label: "4–6 tahun", refKg: 19, energy: 1400, proG: 25, fatG: 50, carbG: 220, water: 1450}, true
	case "7_9_thn":
		return akgEntry{label: "7–9 tahun", refKg: 27, energy: 1650, proG: 40, fatG: 55, carbG: 250, water: 1650}, true
	case "10_12_thn":
		if gender == "female" {
			return akgEntry{label: "10–12 tahun (Perempuan)", refKg: 38, energy: 1900, proG: 55, fatG: 65, carbG: 280, water: 1850}, true
		}
		return akgEntry{label: "10–12 tahun (Laki-laki)", refKg: 36, energy: 2000, proG: 50, fatG: 65, carbG: 300, water: 1850}, true
	case "13_15_thn":
		if gender == "female" {
			return akgEntry{label: "13–15 tahun (Perempuan)", refKg: 48, energy: 2050, proG: 65, fatG: 70, carbG: 300, water: 2100}, true
		}
		return akgEntry{label: "13–15 tahun (Laki-laki)", refKg: 50, energy: 2400, proG: 70, fatG: 80, carbG: 350, water: 2100}, true
	case "16_18_thn":
		if gender == "female" {
			return akgEntry{label: "16–18 tahun (Perempuan)", refKg: 52, energy: 2100, proG: 65, fatG: 70, carbG: 300, water: 2150}, true
		}
		return akgEntry{label: "16–18 tahun (Laki-laki)", refKg: 60, energy: 2650, proG: 75, fatG: 85, carbG: 400, water: 2300}, true
	default:
		return akgEntry{}, false
	}
}

func (c *KebutuhanAnakRemaja) Validate(inputs map[string]any) error {
	// Support legacy age_group shortcut
	if _, hasBirth := inputs["birth_date"]; !hasBirth {
		if g := calculator.GetOptionalString(inputs, "age_group", ""); g != "" {
			gender := calculator.GetOptionalString(inputs, "gender", "male")
			if _, ok := lookupAKGAnakRemaja(gender, g); !ok {
				return fmt.Errorf("invalid age_group")
			}
			return nil
		}
	}

	gender := calculator.GetOptionalString(inputs, "gender", "male")
	if gender != "male" && gender != "female" {
		return fmt.Errorf("gender must be 'male' or 'female'")
	}
	birthStr, err := calculator.GetString(inputs, "birth_date")
	if err != nil {
		return fmt.Errorf("tanggal lahir wajib diisi")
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
	months := (meas.Sub(birth).Hours() / 24.0) / 30.4375
	if months < 60 || months > 228 {
		return fmt.Errorf("usia %.1f bulan di luar rentang Anak & Remaja (5–18 tahun / 60–228 bulan)", months)
	}
	w, err := calculator.GetFloat(inputs, "weight_kg")
	if err != nil {
		return err
	}
	if err := calculator.ValidateRange("weight_kg", w, 8, 250); err != nil {
		return err
	}
	h, err := calculator.GetFloat(inputs, "height_cm")
	if err != nil {
		return err
	}
	if err := calculator.ValidateRange("height_cm", h, 80, 220); err != nil {
		return err
	}

	method := calculator.GetOptionalString(inputs, "method", "eer")
	switch method {
	case "eer", "rda_ha", "who_akut", "schofield", "obesitas_tee", "kronis_cm", "gizi_buruk", "kalorimetri", "per_kg":
	default:
		return fmt.Errorf("metode %q tidak dikenal", method)
	}
	if method == "kalorimetri" {
		ree, err := calculator.GetFloat(inputs, "ree_kcal")
		if err != nil {
			return fmt.Errorf("hasil kalorimetri indirek wajib diisi")
		}
		if err := calculator.ValidateRange("ree_kcal", ree, 200, 5000); err != nil {
			return err
		}
	}
	if method == "per_kg" {
		kkg, err := calculator.GetFloat(inputs, "kcal_per_kg")
		if err != nil {
			return fmt.Errorf("energi (kkal/kg) wajib diisi")
		}
		if err := calculator.ValidateRange("kcal_per_kg", kkg, 15, 150); err != nil {
			return err
		}
	}
	return nil
}

func (c *KebutuhanAnakRemaja) Calculate(inputs map[string]any) (calculator.CalcResult, error) {
	if _, hasBirth := inputs["birth_date"]; !hasBirth {
		if g := calculator.GetOptionalString(inputs, "age_group", ""); g != "" {
			return c.calculateLegacyAKG(g, inputs)
		}
	}

	gender := calculator.GetOptionalString(inputs, "gender", "male")
	birthStr, _ := calculator.GetString(inputs, "birth_date")
	birth, _ := time.Parse("2006-01-02", birthStr)
	measStr := calculator.GetOptionalString(inputs, "measure_date", time.Now().Format("2006-01-02"))
	meas, _ := time.Parse("2006-01-02", measStr)
	actualW, _ := calculator.GetFloat(inputs, "weight_kg")
	heightCm, _ := calculator.GetFloat(inputs, "height_cm")
	method := calculator.GetOptionalString(inputs, "method", "eer")
	useFTT := calculator.GetOptionalString(inputs, "gagal_tumbuh", "no") == "yes"
	df, _ := calculator.GetOptionalFloat(inputs, "disease_factor", 1.0)
	if df <= 0 {
		df = 1.0
	}
	af, _ := calculator.GetOptionalFloat(inputs, "activity_factor", 1.0)
	if af <= 0 {
		af = 1.0
	}
	sf, _ := calculator.GetOptionalFloat(inputs, "stress_factor", 1.0)
	if sf <= 0 {
		sf = 1.0
	}
	proteinMode := calculator.GetOptionalString(inputs, "protein_mode", "auto")
	proteinVal, _ := calculator.GetOptionalFloat(inputs, "protein_value", 0)
	fatPctOpt, _ := calculator.GetOptionalFloat(inputs, "fat_pct", 0)
	calcFluid := calculator.GetOptionalString(inputs, "fluid_mode", "none") == "calc"

	ageMo := (meas.Sub(birth).Hours() / 24.0) / 30.4375
	ageYr := ageMo / 12.0
	hM := heightCm / 100.0

	usedW := actualW
	usedAgeMo := ageMo
	usedLabel := fmt.Sprintf("BB aktual %.1f kg", actualW)
	steps := []string{
		fmt.Sprintf("Usia: %.1f tahun (%.0f bulan) | BB aktual: %.1f kg | TB: %.1f cm", ageYr, ageMo, actualW, heightCm),
	}

	if (method == "eer" && useFTT) || method == "rda_ha" {
		if haMo, _, err := data.FindXForMedian("hfa_5_19", gender, heightCm); err == nil {
			var bbi float64
			if haMo <= 120 {
				if wLMS, err := data.LookupLMS("wfa_5_10", gender, haMo); err == nil {
					bbi = calculator.Round(wLMS.M, 1)
				}
			} else if bLMS, err := data.LookupLMS("bfa_5_19", gender, haMo); err == nil {
				bbi = calculator.Round(bLMS.M*hM*hM, 1)
			}
			if bbi > 0 {
				usedW = bbi
				usedAgeMo = haMo
				usedLabel = fmt.Sprintf("BBI %.1f kg (usia tinggi %.1f bln)", bbi, haMo)
				steps = append(steps, fmt.Sprintf("Usia tinggi WHO 2007: TB %.1f cm → %.1f bln, BBI = %.1f kg", heightCm, haMo, bbi))
			}
		}
	}

	var (
		totalEnergy float64
		methodName  string
		refText     string
	)

	switch method {
	case "rda_ha":
		akg := lookupAKGAnakByMonth(gender, usedAgeMo)
		methodName = "RDA usia tinggi"
		rdaCustom, _ := calculator.GetOptionalFloat(inputs, "rda_kcal_per_kg", 0)
		if rdaCustom > 0 {
			totalEnergy = calculator.Round(rdaCustom*usedW, 0)
			steps = append(steps, fmt.Sprintf("RDA usia tinggi: %.0f kkal/kg × BBI %.1f kg = %.0f kkal", rdaCustom, usedW, totalEnergy))
		} else {
			base := akg.energy * (usedW / akg.refKg)
			totalEnergy = calculator.Round(base*df, 0)
			steps = append(steps, fmt.Sprintf("RDA usia tinggi (%s): %.0f × (%.1f / %.0f kg) = %.0f kkal", akg.label, akg.energy, usedW, akg.refKg, totalEnergy))
		}
		refText = "AKG 2019 (Permenkes RI No. 28/2019) & WHO 2007 Height-Age"

	case "who_akut":
		methodName = "WHO (sakit akut)"
		var bmr float64
		if ageYr < 10 {
			if gender == "male" {
				bmr = (22.7 * usedW) + 495
			} else {
				bmr = (22.5 * usedW) + 499
			}
		} else {
			if gender == "male" {
				bmr = (17.5 * usedW) + 651
			} else {
				bmr = (12.2 * usedW) + 746
			}
		}
		totalEnergy = calculator.Round(bmr*af*sf, 0)
		steps = append(steps, fmt.Sprintf("WHO BMR = %.0f kkal × FA(%.2f) × FS(%.2f) = %.0f kkal", bmr, af, sf, totalEnergy))
		refText = "WHO/FAO/UNU (1985) — BMR Anak & Remaja"

	case "schofield":
		methodName = "Schofield (sakit akut)"
		var bmr float64
		if ageYr < 10 {
			if gender == "male" {
				bmr = (22.706 * usedW) + 504.3
			} else {
				bmr = (20.315 * usedW) + 485.9
			}
		} else {
			if gender == "male" {
				bmr = (17.686 * usedW) + 658.2
			} else {
				bmr = (13.384 * usedW) + 692.6
			}
		}
		totalEnergy = calculator.Round(bmr*af*sf, 0)
		steps = append(steps, fmt.Sprintf("Schofield BMR = %.0f kkal × FA(%.2f) × FS(%.2f) = %.0f kkal", bmr, af, sf, totalEnergy))
		refText = "Schofield WN (1985) — Pediatric BMR Equations"

	case "obesitas_tee":
		methodName = "Anak obesitas (TEE)"
		paLevel := calculator.GetOptionalString(inputs, "pa_level", "sedentary")
		deficit, _ := calculator.GetOptionalFloat(inputs, "energy_deficit", 0)
		pa := 1.0
		if gender == "male" {
			switch paLevel {
			case "low":
				pa = 1.12
			case "active":
				pa = 1.24
			case "very_active":
				pa = 1.45
			}
			totalEnergy = calculator.Round(114-(50.9*ageYr)+pa*(19.5*actualW+1161.4*hM), 0)
		} else {
			switch paLevel {
			case "low":
				pa = 1.18
			case "active":
				pa = 1.35
			case "very_active":
				pa = 1.60
			}
			totalEnergy = calculator.Round(389-(41.2*ageYr)+pa*(15.0*actualW+701.6*hM), 0)
		}
		steps = append(steps, fmt.Sprintf("IOM TEE Obesitas (PA=%.2f) = %.0f kkal", pa, totalEnergy))
		if deficit > 0 {
			totalEnergy = calculator.Round(totalEnergy-deficit, 0)
			steps = append(steps, fmt.Sprintf("Defisit energi −%.0f kkal → %.0f kkal", deficit, totalEnergy))
		}
		refText = "IOM DRI (2005) — TEE for Overweight/Obese Children"

	case "kronis_cm":
		methodName = "Kondisi kronis (kkal/cm)"
		kcm, _ := calculator.GetOptionalFloat(inputs, "kcal_per_cm", 16.1)
		if kcm <= 0 {
			kcm = 16.1
		}
		totalEnergy = calculator.Round(kcm*heightCm, 0)
		steps = append(steps, fmt.Sprintf("Energi = %.1f kkal/cm × %.1f cm = %.0f kkal", kcm, heightCm, totalEnergy))
		refText = "Krick / Culley — Estimasi Energi Kondisi Kronis (kkal/cm TB)"

	case "gizi_buruk":
		phase := calculator.GetOptionalString(inputs, "gb_phase", "stabilisasi")
		gbCustom, _ := calculator.GetOptionalFloat(inputs, "gb_kcal_per_kg", 0)
		var kcalKg float64
		var pName string
		switch phase {
		case "stabilisasi":
			kcalKg, pName = 90, "Stabilisasi"
		case "rehabilitasi":
			kcalKg, pName = 175, "Rehabilitasi"
		default:
			kcalKg, pName = 115, "Transisi"
		}
		if gbCustom > 0 {
			kcalKg = gbCustom
		}
		methodName = "Gizi buruk — " + pName
		totalEnergy = calculator.Round(kcalKg*actualW, 0)
		steps = append(steps, fmt.Sprintf("Fase %s: %.0f kkal/kg × %.1f kg = %.0f kkal", pName, kcalKg, actualW, totalEnergy))
		refText = "Kemenkes RI / WHO — Tata Laksana Gizi Buruk"

	case "kalorimetri":
		methodName = "Kalorimetri indirek"
		ree, _ := calculator.GetFloat(inputs, "ree_kcal")
		icAF, _ := calculator.GetOptionalFloat(inputs, "ic_af", 1.0)
		if icAF <= 0 {
			icAF = 1.0
		}
		totalEnergy = calculator.Round(ree*icAF*sf, 0)
		steps = append(steps, fmt.Sprintf("Energi = REE(%.0f) × FA(%.2f) × FS(%.2f) = %.0f kkal", ree, icAF, sf, totalEnergy))
		refText = "Indirect Calorimetry"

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
		totalEnergy = calculator.Round(kkg*actualW*pAF*pSF, 0)
		steps = append(steps, fmt.Sprintf("Energi = %.0f kkal/kg × %.1f kg × FA(%.2f) × FS(%.2f) = %.0f kkal", kkg, actualW, pAF, pSF, totalEnergy))
		refText = "Estimasi Praktis kkal/kg BB"

	default: // EER (PERSAGI & ASDI 2025 / IOM DRI)
		methodName = "EER (PERSAGI & ASDI 2025)"
		pa := 1.13
		var base float64
		if gender == "male" {
			base = 88.5 - (61.9 * ageYr) + pa*(26.7*usedW+903*hM) + 25
		} else {
			pa = 1.16
			base = 135.3 - (30.8 * ageYr) + pa*(10.0*usedW+934*hM) + 25
		}
		totalEnergy = calculator.Round(base*df, 0)
		steps = append(steps, fmt.Sprintf("EER dasar (%s) = %.0f kkal × DF(%.2f) = %.0f kkal", usedLabel, base, df, totalEnergy))
		refText = "PERSAGI & ASDI (2025) / IOM DRI Estimated Energy Requirement"
	}

	// Protein
	var proG float64
	switch proteinMode {
	case "pct":
		pct := proteinVal
		if pct <= 0 {
			pct = 15
		}
		proG = calculator.Round((totalEnergy*(pct/100.0))/4.0, 1)
	case "g_per_kg":
		gkg := proteinVal
		if gkg <= 0 {
			gkg = 1.0
		}
		proG = calculator.Round(gkg*usedW, 1)
	default:
		proG = calculator.Round((totalEnergy*0.15)/4.0, 1)
	}
	proPct := calculator.Round((proG*4.0*100.0)/totalEnergy, 1)

	fatPct := fatPctOpt
	if fatPct <= 0 {
		fatPct = 27
	}
	fatG := calculator.Round((totalEnergy*(fatPct/100.0))/9.0, 1)
	carbKcal := math.Max(0, totalEnergy-(proG*4.0)-(fatG*9.0))
	carbG := calculator.Round(carbKcal/4.0, 1)
	carbPct := calculator.Round((carbG*4.0*100.0)/totalEnergy, 1)

	metrics := []calculator.Metric{
		{Key: "energy", Label: "Energi", Value: totalEnergy, Unit: "kkal", Interpretation: methodName},
		{Key: "protein_g", Label: "Protein", Value: proG, Unit: "g", Interpretation: fmt.Sprintf("%.1f%% energi", proPct)},
		{Key: "fat_g", Label: "Lemak", Value: fatG, Unit: "g", Interpretation: fmt.Sprintf("%.0f%% energi", fatPct)},
		{Key: "carb_g", Label: "Karbohidrat", Value: carbG, Unit: "g", Interpretation: fmt.Sprintf("%.1f%% energi", carbPct)},
	}
	copyText := fmt.Sprintf("Keb. Anak/Remaja (%.1f thn, %s): %.0f kkal | P %.1f g | L %.1f g | KH %.1f g",
		ageYr, methodName, totalEnergy, proG, fatG, carbG)

	if calcFluid {
		var fluid float64
		if usedW <= 10 {
			fluid = usedW * 100
		} else if usedW <= 20 {
			fluid = 1000 + (usedW-10)*50
		} else {
			fluid = 1500 + (usedW-20)*20
		}
		fluid = calculator.Round(fluid, 0)
		metrics = append(metrics, calculator.Metric{
			Key: "fluid_ml", Label: "Cairan (Holliday-Segar)", Value: fluid, Unit: "mL/hari",
		})
		steps = append(steps, fmt.Sprintf("Cairan (Holliday-Segar, %.1f kg) = %.0f mL/hari", usedW, fluid))
		copyText += fmt.Sprintf(" | Cairan %.0f mL", fluid)
	}

	return calculator.CalcResult{
		Slug:       c.Slug(),
		Summary:    calculator.Summary{Headline: fmt.Sprintf("Kebutuhan Anak/Remaja: %.0f kkal/hari", totalEnergy), Status: "info"},
		HeroLabel:  fmt.Sprintf("Kebutuhan energi (%.1f thn)", ageYr),
		HeroSub:    fmt.Sprintf("%s · %s", methodName, usedLabel),
		HeroValue:  fmt.Sprintf("%.0f kkal", totalEnergy),
		Metrics:    metrics,
		Steps:      steps,
		References: []string{refText, "WHO Growth Reference 2007"},
		CopyText:   copyText,
	}, nil
}

func (c *KebutuhanAnakRemaja) calculateLegacyAKG(group string, inputs map[string]any) (calculator.CalcResult, error) {
	gender := calculator.GetOptionalString(inputs, "gender", "male")
	mode := calculator.GetOptionalString(inputs, "calc_mode", "akg")
	w, _ := calculator.GetOptionalFloat(inputs, "weight_kg", 0)
	ref, _ := lookupAKGAnakRemaja(gender, group)
	factor := 1.0
	if mode == "by_weight" && w > 0 {
		factor = w / ref.refKg
	}
	energy := calculator.Round(ref.energy*factor, 0)
	pro := calculator.Round(ref.proG*factor, 1)
	fat := calculator.Round(ref.fatG*factor, 1)
	carb := calculator.Round(ref.carbG*factor, 1)
	water := calculator.Round(ref.water*factor, 0)
	return calculator.CalcResult{
		Slug:      c.Slug(),
		Summary:   calculator.Summary{Headline: fmt.Sprintf("Kebutuhan Anak/Remaja (%s): %.0f kkal/hari", ref.label, energy), Status: "info"},
		HeroLabel: fmt.Sprintf("Kebutuhan Energi (%s)", ref.label),
		HeroSub:   "AKG 2019",
		HeroValue: fmt.Sprintf("%.0f kkal", energy),
		Metrics: []calculator.Metric{
			{Key: "energy", Label: "Energi", Value: energy, Unit: "kkal"},
			{Key: "protein_g", Label: "Protein", Value: pro, Unit: "g"},
			{Key: "fat_g", Label: "Lemak", Value: fat, Unit: "g"},
			{Key: "carb_g", Label: "Karbohidrat", Value: carb, Unit: "g"},
			{Key: "water_ml", Label: "Air / Cairan", Value: water, Unit: "mL/hari"},
		},
		Steps:      []string{fmt.Sprintf("Acuan AKG 2019 (%s): %.0f kkal", ref.label, energy)},
		References: []string{"AKG 2019 (Permenkes RI No. 28 Tahun 2019)"},
		CopyText:   fmt.Sprintf("Keb. Anak/Remaja %s: %.0f kkal | P %.1f g | L %.1f g | KH %.1f g", ref.label, energy, pro, fat, carb),
	}, nil
}

func lookupAKGAnakByMonth(gender string, ageMo float64) akgEntry {
	switch {
	case ageMo < 84:
		e, _ := lookupAKGAnakRemaja(gender, "4_6_thn")
		return e
	case ageMo < 120:
		e, _ := lookupAKGAnakRemaja(gender, "7_9_thn")
		return e
	case ageMo < 156:
		e, _ := lookupAKGAnakRemaja(gender, "10_12_thn")
		return e
	case ageMo < 192:
		e, _ := lookupAKGAnakRemaja(gender, "13_15_thn")
		return e
	default:
		e, _ := lookupAKGAnakRemaja(gender, "16_18_thn")
		return e
	}
}
