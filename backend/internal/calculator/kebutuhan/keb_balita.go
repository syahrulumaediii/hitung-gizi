package kebutuhan

import (
	"fmt"
	"math"
	"time"

	"hitung-gizi-api/internal/calculator"
	"hitung-gizi-api/internal/data"
)

type akgEntry struct {
	label  string
	refKg  float64
	energy float64
	proG   float64
	fatG   float64
	carbG  float64
	water  float64
}

var akgBalita = map[string]akgEntry{
	"0_5_bln":  {label: "0–5 bulan", refKg: 6, energy: 550, proG: 9, fatG: 31, carbG: 59, water: 700},
	"6_11_bln": {label: "6–11 bulan", refKg: 9, energy: 800, proG: 15, fatG: 35, carbG: 105, water: 900},
	"1_3_thn":  {label: "1–3 tahun", refKg: 13, energy: 1350, proG: 20, fatG: 45, carbG: 215, water: 1150},
	"4_6_thn":  {label: "4–6 tahun", refKg: 19, energy: 1400, proG: 25, fatG: 50, carbG: 220, water: 1450},
}

type KebutuhanBalita struct{}

func NewKebutuhanBalita() *KebutuhanBalita { return &KebutuhanBalita{} }
func (c *KebutuhanBalita) Slug() string    { return "keb-balita" }

func (c *KebutuhanBalita) Validate(inputs map[string]any) error {
	// Support legacy age_group payload seamlessly
	if _, hasBirth := inputs["birth_date"]; !hasBirth {
		if g := calculator.GetOptionalString(inputs, "age_group", ""); g != "" {
			if _, ok := akgBalita[g]; !ok {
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
	days := meas.Sub(birth).Hours() / 24.0
	if days > 1856 {
		return fmt.Errorf("usia %.1f bulan melebihi rentang Balita (0–59 bulan)", days/30.4375)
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
	if err := calculator.ValidateRange("height_cm", h, 35, 130); err != nil {
		return err
	}
	sf, err := calculator.GetOptionalFloat(inputs, "disease_factor", 1.0)
	if err != nil {
		return err
	}
	return calculator.ValidateRange("disease_factor", sf, 0.5, 2.5)
}

func (c *KebutuhanBalita) Calculate(inputs map[string]any) (calculator.CalcResult, error) {
	// Legacy age_group shortcut (keeps backward compatibility)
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
	sf, _ := calculator.GetOptionalFloat(inputs, "disease_factor", 1.0)
	if sf <= 0 {
		sf = 1.0
	}
	proteinMode := calculator.GetOptionalString(inputs, "protein_mode", "auto")
	proteinVal, _ := calculator.GetOptionalFloat(inputs, "protein_value", 0)
	fatPctOpt, _ := calculator.GetOptionalFloat(inputs, "fat_pct", 0)
	calcFluid := calculator.GetOptionalString(inputs, "fluid_mode", "none") == "calc"

	ageDays := math.Round(meas.Sub(birth).Hours() / 24.0)
	ageMo := ageDays / 30.4375
	ageYr := ageMo / 12.0

	usedW := actualW
	usedAgeMo := ageMo
	usedLabel := fmt.Sprintf("BB aktual %.1f kg", actualW)
	steps := []string{
		fmt.Sprintf("Usia: %.1f bulan (%.2f tahun) | BB aktual: %.1f kg | PB/TB: %.1f cm", ageMo, ageYr, actualW, heightCm),
	}

	// Optional FTT (gagal tumbuh) or RDA Usia Tinggi: lookup Height-Age & BBI from WHO 2006 LMS
	if useFTT || method == "rda_ha" {
		if haDays, _, err := data.FindXForMedian("lhfa_0_5", gender, heightCm); err == nil {
			if wLMS, err := data.LookupLMS("wfa_0_5", gender, haDays); err == nil {
				bbi := calculator.Round(wLMS.M, 1)
				haMo := haDays / 30.4375
				usedW = bbi
				usedAgeMo = haMo
				usedLabel = fmt.Sprintf("BBI %.1f kg (usia tinggi %.1f bln)", bbi, haMo)
				steps = append(steps, fmt.Sprintf("Gagal tumbuh / usia tinggi: TB %.1f cm → Usia tinggi %.1f bln, BBI WHO = %.1f kg", heightCm, haMo, bbi))
			}
		}
	}

	var (
		baseEnergy float64
		methodName string
		refText    string
	)

	switch method {
	case "schofield":
		methodName = "Schofield (BMR × 1.3)"
		var bmr float64
		if ageYr < 3 {
			if gender == "male" {
				bmr = (59.512 * usedW) - 30.4
			} else {
				bmr = (58.317 * usedW) - 31.1
			}
		} else {
			if gender == "male" {
				bmr = (22.706 * usedW) + 504.3
			} else {
				bmr = (20.315 * usedW) + 485.9
			}
		}
		baseEnergy = bmr * 1.3
		steps = append(steps, fmt.Sprintf("Schofield BMR = %.0f kkal × AF(1.3) = %.0f kkal", bmr, baseEnergy))
		refText = "Schofield WN (1985) — Basal Metabolic Rate Equations"

	case "akg", "rda_ha":
		akg := lookupAKGBalitaByMonth(usedAgeMo)
		if method == "rda_ha" {
			methodName = "RDA Usia Tinggi (AKG 2019)"
			baseEnergy = akg.energy * (usedW / akg.refKg)
			steps = append(steps, fmt.Sprintf("RDA usia tinggi: %.0f kkal × (%.1f / %.0f kg) = %.0f kkal", akg.energy, usedW, akg.refKg, baseEnergy))
		} else {
			methodName = "AKG 2019 (Permenkes No. 28/2019)"
			baseEnergy = akg.energy
			steps = append(steps, fmt.Sprintf("Acuan AKG 2019 (%s) = %.0f kkal", akg.label, baseEnergy))
		}
		refText = "AKG 2019 (Permenkes RI No. 28 Tahun 2019)"

	case "gizi_buruk":
		methodName = "Gizi Buruk (WHO/Kemenkes Transisi 100–150 kkal/kg)"
		baseEnergy = 125.0 * actualW
		steps = append(steps, fmt.Sprintf("Estimasi fase transisi/rehabilitasi: 125 kkal/kg × %.1f kg = %.0f kkal (stabilisasi: %.0f–%.0f; rehab: %.0f–%.0f kkal)",
			actualW, baseEnergy, 80*actualW, 100*actualW, 150*actualW, 220*actualW))
		refText = "Kemenkes RI / WHO — Tata Laksana Gizi Buruk Balita"

	case "prematur":
		methodName = "Bayi Prematur / BBLR (120 kkal/kg)"
		baseEnergy = 120.0 * actualW
		steps = append(steps, fmt.Sprintf("Estimasi prematur/BBLR: 120 kkal/kg × %.1f kg = %.0f kkal (rentang 110–130 kkal/kg)", actualW, baseEnergy))
		refText = "ESPEN / IDAI — Rekomendasi Nutrisi Bayi Prematur & BBLR"

	default: // EER (IOM DRI / PERSAGI & ASDI)
		methodName = "EER (PERSAGI & ASDI 2025 / IOM DRI)"
		hM := heightCm / 100.0
		switch {
		case usedAgeMo < 4:
			baseEnergy = (89*usedW - 100) + 175
		case usedAgeMo < 7:
			baseEnergy = (89*usedW - 100) + 56
		case usedAgeMo < 13:
			baseEnergy = (89*usedW - 100) + 22
		case usedAgeMo < 36:
			baseEnergy = (89*usedW - 100) + 20
		default:
			pa := 1.13 // low active toddler default
			if gender == "male" {
				baseEnergy = 88.5 - (61.9 * ageYr) + pa*(26.7*usedW+903*hM) + 20
			} else {
				pa = 1.16
				baseEnergy = 135.3 - (30.8 * ageYr) + pa*(10.0*usedW+934*hM) + 20
			}
		}
		steps = append(steps, fmt.Sprintf("EER dasar (%s) = %.0f kkal", usedLabel, baseEnergy))
		refText = "PERSAGI & ASDI (2025) / IOM DRI Estimated Energy Requirement"
	}

	totalEnergy := calculator.Round(baseEnergy*sf, 0)
	if sf != 1.0 {
		steps = append(steps, fmt.Sprintf("Faktor penyakit × %.2f → Total energi = %.0f kkal", sf, totalEnergy))
	}

	// Protein
	var proG float64
	switch proteinMode {
	case "pct":
		pct := proteinVal
		if pct <= 0 {
			pct = 12
		}
		proG = calculator.Round((totalEnergy*(pct/100.0))/4.0, 1)
	case "g_per_kg":
		gkg := proteinVal
		if gkg <= 0 {
			gkg = 1.5
		}
		proG = calculator.Round(gkg*usedW, 1)
	default: // auto
		switch {
		case method == "prematur":
			proG = calculator.Round(3.5*actualW, 1)
		case method == "gizi_buruk":
			proG = calculator.Round(2.5*actualW, 1)
		case usedAgeMo < 6:
			proG = calculator.Round(1.52*usedW, 1)
		case usedAgeMo < 12:
			proG = calculator.Round(1.2*usedW, 1)
		default:
			proG = calculator.Round((totalEnergy*0.12)/4.0, 1)
		}
	}
	proPct := calculator.Round((proG*4.0*100.0)/totalEnergy, 1)

	// Fat
	fatPct := fatPctOpt
	if fatPct <= 0 {
		if usedAgeMo < 12 {
			fatPct = 40
		} else if usedAgeMo < 36 {
			fatPct = 35
		} else {
			fatPct = 30
		}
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

	copyText := fmt.Sprintf("Keb. Gizi Balita (%.1f bln, %s): %.0f kkal | P %.1f g | L %.1f g | KH %.1f g",
		ageMo, methodName, totalEnergy, proG, fatG, carbG)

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
		Slug: c.Slug(),
		Summary: calculator.Summary{
			Headline: fmt.Sprintf("Kebutuhan Balita: %.0f kkal/hari", totalEnergy),
			Status:   "info",
		},
		HeroLabel:  "Kebutuhan energi balita",
		HeroSub:    fmt.Sprintf("%s · %s", methodName, usedLabel),
		HeroValue:  fmt.Sprintf("%.0f kkal", totalEnergy),
		Metrics:    metrics,
		Steps:      steps,
		References: []string{refText, "WHO Child Growth Standards 2006 (Height-Age & BBI)"},
		CopyText:   copyText,
	}, nil
}

func (c *KebutuhanBalita) calculateLegacyAKG(group string, inputs map[string]any) (calculator.CalcResult, error) {
	ref := akgBalita[group]
	mode := calculator.GetOptionalString(inputs, "calc_mode", "akg")
	w, _ := calculator.GetOptionalFloat(inputs, "weight_kg", 0)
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
		Summary:   calculator.Summary{Headline: fmt.Sprintf("Kebutuhan Balita (%s): %.0f kkal/hari", ref.label, energy), Status: "info"},
		HeroLabel: fmt.Sprintf("Kebutuhan Energi Balita (%s)", ref.label),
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
		CopyText:   fmt.Sprintf("Keb. Balita %s: %.0f kkal | P %.1f g | L %.1f g | KH %.1f g", ref.label, energy, pro, fat, carb),
	}, nil
}

func lookupAKGBalitaByMonth(ageMo float64) akgEntry {
	switch {
	case ageMo < 6:
		return akgBalita["0_5_bln"]
	case ageMo < 12:
		return akgBalita["6_11_bln"]
	case ageMo < 48:
		return akgBalita["1_3_thn"]
	default:
		return akgBalita["4_6_thn"]
	}
}
