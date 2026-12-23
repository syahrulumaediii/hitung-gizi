package antropometri

import (
	"fmt"

	"hitung-gizi-api/internal/calculator"
)

type EstimasiTB struct{}

func NewEstimasiTB() *EstimasiTB { return &EstimasiTB{} }
func (c *EstimasiTB) Slug() string { return "estimasi-tb" }

func (c *EstimasiTB) Validate(inputs map[string]any) error {
	method := calculator.GetOptionalString(inputs, "method", "chumlea")
	switch method {
	case "chumlea", "cheng", "fatmah",
		"tarnowski", "mulyasari_ulna", "madden", "ilayperuma", "must_elia", "pureepatpong", "thummar",
		"sarma", "banerjee", "ahmad",
		// backward compat
		"knee_height", "demispan", "armspan":
	default:
		return fmt.Errorf("rumus %q tidak dikenal", method)
	}

	if method != "thummar" && method != "ahmad" && method != "armspan" {
		gender, err := calculator.GetString(inputs, "gender")
		if err != nil {
			return err
		}
		if gender != "male" && gender != "female" {
			return fmt.Errorf("gender must be 'male' or 'female'")
		}
	}

	if method == "chumlea" || method == "cheng" || method == "must_elia" || method == "knee_height" {
		age, err := calculator.GetFloat(inputs, "age_yr")
		if err != nil {
			return err
		}
		if err := calculator.ValidateRange("age_yr", age, 18, 120); err != nil {
			return err
		}
	}

	// Accept either specific field or legacy `value_cm`
	fieldKey := tbInputFieldForMethod(method)
	val, err := calculator.GetOptionalFloat(inputs, fieldKey, 0)
	if err != nil {
		return err
	}
	if val <= 0 {
		val, err = calculator.GetFloat(inputs, "value_cm")
		if err != nil {
			return fmt.Errorf("%s wajib diisi", fieldKey)
		}
	}
	return calculator.ValidateRange(fieldKey, val, 10, 240)
}

func tbInputFieldForMethod(method string) string {
	switch method {
	case "chumlea", "cheng", "fatmah", "knee_height":
		return "knee_height_cm"
	case "tarnowski", "mulyasari_ulna", "madden", "ilayperuma", "must_elia", "pureepatpong", "thummar":
		return "ulna_cm"
	case "sarma", "armspan":
		return "armspan_cm"
	case "banerjee":
		return "tibia_cm"
	case "ahmad":
		return "fibula_cm"
	default:
		return "value_cm"
	}
}

func (c *EstimasiTB) Calculate(inputs map[string]any) (calculator.CalcResult, error) {
	method := calculator.GetOptionalString(inputs, "method", "chumlea")
	gender := calculator.GetOptionalString(inputs, "gender", "male")
	age, _ := calculator.GetOptionalFloat(inputs, "age_yr", 40)

	fieldKey := tbInputFieldForMethod(method)
	val, _ := calculator.GetOptionalFloat(inputs, fieldKey, 0)
	if val <= 0 {
		val, _ = calculator.GetFloat(inputs, "value_cm")
	}

	est, label, formula, ref := computeTB(method, gender, age, val)
	estRounded := calculator.Round(est, 1)

	var comp *calculator.ComparisonTable
	switch method {
	case "chumlea", "cheng", "fatmah", "knee_height":
		comp = buildTBKneeComparison(method, gender, age, val)
	case "tarnowski", "mulyasari_ulna", "madden", "ilayperuma", "must_elia", "pureepatpong", "thummar":
		comp = buildTBUlnaComparison(method, gender, age, val)
	}

	return calculator.CalcResult{
		Slug:       c.Slug(),
		Summary:    calculator.Summary{Headline: fmt.Sprintf("Estimasi Tinggi Badan: %.1f cm", estRounded), Status: "info"},
		HeroLabel:  "Estimasi tinggi badan",
		HeroSub:    label,
		HeroValue:  fmt.Sprintf("%.1f cm", estRounded),
		Comparison: comp,
		Metrics: []calculator.Metric{
			{Key: "estimated_height_cm", Label: "Estimasi TB", Value: estRounded, Unit: "cm", Interpretation: label},
			{Key: "input_value_cm", Label: "Pengukuran", Value: val, Unit: "cm"},
		},
		Steps:      []string{formula},
		References: []string{ref},
		CopyText:   fmt.Sprintf("Estimasi TB (%s): %.1f cm", label, estRounded),
	}, nil
}

func computeTB(method, gender string, age, val float64) (est float64, label, formula, ref string) {
	switch method {
	case "cheng":
		label = "Cheng dkk. (2001)"
		if gender == "male" {
			est = 85.10 + (1.73 * val) - (0.11 * age)
			formula = fmt.Sprintf("TB = 85.10 + (1.73 × %.1f) − (0.11 × %.0f) = %.1f cm", val, age, est)
		} else {
			est = 91.45 + (1.53 * val) - (0.16 * age)
			formula = fmt.Sprintf("TB = 91.45 + (1.53 × %.1f) − (0.16 × %.0f) = %.1f cm", val, age, est)
		}
		ref = "Cheng HS et al. (2001) — Chang Gung Med J"

	case "fatmah":
		label = "Fatmah dkk. (2008)"
		if gender == "male" {
			est = 56.343 + (2.102 * val)
			formula = fmt.Sprintf("TB = 56.343 + (2.102 × %.1f) = %.1f cm", val, est)
		} else {
			est = 62.682 + (1.889 * val)
			formula = fmt.Sprintf("TB = 62.682 + (1.889 × %.1f) = %.1f cm", val, est)
		}
		ref = "Fatmah (2008) — Prediksi Tinggi Badan Lansia Indonesia (Etnis Jawa)"

	case "tarnowski":
		label = "Tarnowski dkk. (2017)"
		sex := 1.0
		if gender == "female" {
			sex = 2.0
		}
		est = 153.492 - (7.97 * sex) + (0.974 * val)
		formula = fmt.Sprintf("TB = 153.492 − (7.97 × %.0f) + (0.974 × %.1f) = %.1f cm", sex, val, est)
		ref = "Tarnowski MS et al. (2017/2018) — Nutr Clin Pract"

	case "mulyasari_ulna":
		label = "Mulyasari dan Purbowati (2018)"
		jk := 0.0
		if gender == "female" {
			jk = 1.0
		}
		est = (2.525 * val) - (5.828 * jk) + 99.384
		formula = fmt.Sprintf("TB = (2.525 × %.1f) − (5.828 × %.0f) + 99.384 = %.1f cm", val, jk, est)
		ref = "Mulyasari I & Purbowati (2018) — Jurnal Gizi Indonesia"

	case "madden":
		label = "Madden dkk. (2020)"
		if gender == "male" {
			est = (3.26 * val) + 83.58
			formula = fmt.Sprintf("TB = (3.26 × %.1f) + 83.58 = %.1f cm", val, est)
		} else {
			est = (3.26 * val) + 77.62
			formula = fmt.Sprintf("TB = (3.26 × %.1f) + 77.62 = %.1f cm", val, est)
		}
		ref = "Madden AM et al. (2020) — Clinical Nutrition (Asian Adult Equations)"

	case "ilayperuma":
		label = "Ilayperuma dkk. (2010)"
		if gender == "male" {
			est = 97.252 + (2.645 * val)
			formula = fmt.Sprintf("TB = 97.252 + (2.645 × %.1f) = %.1f cm", val, est)
		} else {
			est = 68.777 + (3.536 * val)
			formula = fmt.Sprintf("TB = 68.777 + (3.536 × %.1f) = %.1f cm", val, est)
		}
		ref = "Ilayperuma I et al. (2010) — Estimation of Personal Stature from Ulna"

	case "must_elia":
		label = "MUST (Elia dkk., 2011)"
		if gender == "male" {
			if age < 65 {
				est = (3.60 * val) + 79.2
				formula = fmt.Sprintf("TB (Pria <65 thn) = (3.60 × %.1f) + 79.2 = %.1f cm", val, est)
			} else {
				est = (3.11 * val) + 87.2
				formula = fmt.Sprintf("TB (Pria ≥65 thn) = (3.11 × %.1f) + 87.2 = %.1f cm", val, est)
			}
		} else {
			if age < 65 {
				est = (2.77 * val) + 95.6
				formula = fmt.Sprintf("TB (Wanita <65 thn) = (2.77 × %.1f) + 95.6 = %.1f cm", val, est)
			} else {
				est = (3.26 * val) + 79.6
				formula = fmt.Sprintf("TB (Wanita ≥65 thn) = (3.26 × %.1f) + 79.6 = %.1f cm", val, est)
			}
		}
		ref = "BAPEN / Elia M (2011) — MUST Ulna Height Estimation"

	case "pureepatpong":
		label = "Pureepatpong dkk. (2012)"
		if gender == "male" {
			est = 64.605 + (3.8089 * val)
			formula = fmt.Sprintf("TB = 64.605 + (3.8089 × %.1f) = %.1f cm", val, est)
		} else {
			est = 66.377 + (3.5796 * val)
			formula = fmt.Sprintf("TB = 66.377 + (3.5796 × %.1f) = %.1f cm", val, est)
		}
		ref = "Pureepatpong N et al. (2012) — Siriraj Med J"

	case "thummar":
		label = "Thummar dkk. (2011)"
		est = 65.76 + (3.67 * val)
		formula = fmt.Sprintf("TB = 65.76 + (3.67 × %.1f) = %.1f cm", val, est)
		ref = "Thummar B et al. (2011) — NJIRM"

	case "sarma":
		label = "Sarma dkk. (2020)"
		if gender == "male" {
			est = 1.060 + (0.954 * val)
			formula = fmt.Sprintf("TB = 1.060 + (0.954 × %.1f) = %.1f cm", val, est)
		} else {
			est = 0.150 + (0.962 * val)
			formula = fmt.Sprintf("TB = 0.150 + (0.962 × %.1f) = %.1f cm", val, est)
		}
		ref = "Sarma A et al. (2020) — J Family Med Prim Care"

	case "banerjee":
		label = "Banerjee dkk. (2015)"
		if gender == "male" {
			est = 71.361 + (2.575 * val)
			formula = fmt.Sprintf("TB = 71.361 + (2.575 × %.1f) = %.1f cm", val, est)
		} else {
			est = 65.344 + (2.691 * val)
			formula = fmt.Sprintf("TB = 65.344 + (2.691 × %.1f) = %.1f cm", val, est)
		}
		ref = "Banerjee M et al. (2015) — IJBAMR"

	case "ahmad":
		label = "Ahmad dkk. (2014)"
		est = 46.881 + (2.847 * val)
		formula = fmt.Sprintf("TB = 46.881 + (2.847 × %.1f) = %.1f cm", val, est)
		ref = "Ahmad N et al. (2014) — J Evid Based Med Healthc"

	case "armspan":
		label = "Rentang Lengan (Armspan)"
		est = val
		formula = fmt.Sprintf("TB ≈ Armspan = %.1f cm", val)
		ref = "WHO Antropometri"

	case "demispan":
		label = "Demispan (Bassey, 1986)"
		if gender == "male" {
			est = (1.40 * val) + 57.8
		} else {
			est = (1.35 * val) + 60.1
		}
		formula = fmt.Sprintf("TB (Demispan %.1f cm) = %.1f cm", val, est)
		ref = "Bassey (1986)"

	default: // chumlea / knee_height
		label = "Chumlea dkk. (1985)"
		if gender == "male" {
			est = 64.19 - (0.04 * age) + (2.02 * val)
			formula = fmt.Sprintf("TB = 64.19 − (0.04 × %.0f) + (2.02 × %.1f) = %.1f cm", age, val, est)
		} else {
			est = 84.88 - (0.24 * age) + (1.83 * val)
			formula = fmt.Sprintf("TB = 84.88 − (0.24 × %.0f) + (1.83 × %.1f) = %.1f cm", age, val, est)
		}
		ref = "Chumlea WC et al. (1985) — Stature from Knee Height"
	}
	return
}

func buildTBKneeComparison(selected, gender string, age, val float64) *calculator.ComparisonTable {
	items := []struct {
		key, pop, badge string
	}{
		{"chumlea", "Lansia Amerika Serikat (NHANES)", ""},
		{"cheng", "Dewasa Taiwan / Asia Timur", ""},
		{"fatmah", "Lansia Indonesia (etnis Jawa)", "Indonesia"},
	}
	return buildTBComparison("Bandingkan rumus tinggi lutut (data yang sama)", selected, gender, age, val, items)
}

func buildTBUlnaComparison(selected, gender string, age, val float64) *calculator.ComparisonTable {
	items := []struct {
		key, pop, badge string
	}{
		{"mulyasari_ulna", "Dewasa Indonesia (19–29 tahun)", "Indonesia"},
		{"madden", "Dewasa Asia (Clinical Nutrition)", ""},
		{"must_elia", "Dewasa Eropa / UK (BAPEN MUST)", ""},
		{"pureepatpong", "Dewasa Thailand / Asia Tenggara", ""},
		{"ilayperuma", "Dewasa Sri Lanka", ""},
		{"tarnowski", "Pasien ICU dewasa Brasil", ""},
		{"thummar", "Dewasa India (Gujarat)", ""},
	}
	return buildTBComparison("Bandingkan rumus panjang ulna (data yang sama)", selected, gender, age, val, items)
}

func buildTBComparison(title, selected, gender string, age, val float64, items []struct {
	key, pop, badge string
}) *calculator.ComparisonTable {
	rows := make([]calculator.ComparisonRow, 0, len(items))
	minV, maxV := 999.0, 0.0
	for _, it := range items {
		est, lbl, _, _ := computeTB(it.key, gender, age, val)
		r := calculator.Round(est, 1)
		if r < minV {
			minV = r
		}
		if r > maxV {
			maxV = r
		}
		rows = append(rows, calculator.ComparisonRow{
			Name:       lbl,
			Population: it.pop,
			Badge:      it.badge,
			Result:     fmt.Sprintf("%.1f cm", r),
			IsSelected: it.key == selected,
		})
	}
	diff := calculator.Round(maxV-minV, 1)
	return &calculator.ComparisonTable{
		Title:   title,
		Summary: fmt.Sprintf("Hasil %d rumus berkisar %.1f–%.1f cm (selisih %.1f cm). Pilih rumus yang populasinya paling mirip dengan pasien.", len(rows), minV, maxV, diff),
		Rows:    rows,
	}
}
