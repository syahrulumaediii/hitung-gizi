package calculator_test

import (
	"testing"

	"hitung-gizi-api/internal/calculator/antropometri"
	"hitung-gizi-api/internal/calculator/klinis"
	"hitung-gizi-api/internal/calculator/menu"
	"hitung-gizi-api/internal/calculator/skrining"
)

func TestFase5Calculators(t *testing.T) {
	t.Run("koreksi-amputasi", func(t *testing.T) {
		c := antropometri.NewKoreksiAmputasi()
		res, err := c.Calculate(map[string]any{"current_weight_kg": 60.0, "left_leg": "entire_leg"})
		if err != nil {
			t.Fatal(err)
		}
		// 60 / (1 - 0.16) = 71.4
		if res.Metrics[0].Value != 71.4 {
			t.Fatalf("expected 71.4, got %v", res.Metrics[0].Value)
		}
	})

	t.Run("skrining-stamp", func(t *testing.T) {
		c := skrining.NewSTAMP()
		res, err := c.Calculate(map[string]any{"diagnosis": "definite", "intake": "decreased", "anthropometry": "normal"})
		if err != nil {
			t.Fatal(err)
		}
		if res.Metrics[0].Value != 5 || res.Summary.Status != "danger" {
			t.Fatalf("expected STAMP 5 danger, got %v / %s", res.Metrics[0].Value, res.Summary.Status)
		}
	})

	t.Run("skrining-mnutric", func(t *testing.T) {
		c := skrining.NewMNUTRIC()
		res, err := c.Calculate(map[string]any{
			"age": "50_74", "apache_ii": "20_27", "sofa": "6_9", "comorbidities": "gte_2", "hosp_days": "lt_1",
		})
		if err != nil {
			t.Fatal(err)
		}
		if res.Metrics[0].Value != 5 || res.Summary.Status != "danger" {
			t.Fatalf("expected mNUTRIC 5 danger, got %v / %s", res.Metrics[0].Value, res.Summary.Status)
		}
	})

	t.Run("skrining-nri", func(t *testing.T) {
		c := skrining.NewNRI()
		res, err := c.Calculate(map[string]any{"albumin_g_dl": 3.5, "current_weight_kg": 60.0, "usual_weight_kg": 60.0})
		if err != nil {
			t.Fatal(err)
		}
		// 1.519 * 35 + 41.7 = 94.865 -> 94.9 (sedang / warning)
		if res.Metrics[0].Value != 94.9 || res.Summary.Status != "warning" {
			t.Fatalf("expected NRI 94.9 warning, got %v / %s", res.Metrics[0].Value, res.Summary.Status)
		}
	})

	t.Run("kalkulator-parenteral", func(t *testing.T) {
		c := klinis.NewKalkulatorParenteral()
		res, err := c.Calculate(map[string]any{
			"dextrose_g": 150.0, "amino_acid_g": 60.0, "lipid_g": 40.0, "total_volume_l": 1.5,
		})
		if err != nil {
			t.Fatal(err)
		}
		// kcal = 510 + 240 + 400 = 1150; osm = (750+600+60)/1.5 = 940 (>=900 warning)
		if res.Metrics[0].Value != 1150.0 || res.Summary.Status != "warning" {
			t.Fatalf("expected 1150 kcal warning, got %v / %s", res.Metrics[0].Value, res.Summary.Status)
		}
	})

	t.Run("meal-plan-otomatis", func(t *testing.T) {
		c := menu.NewMealPlanOtomatis()
		res, err := c.Calculate(map[string]any{"target_kcal": 2000.0, "diet_type": "dm", "meal_freq": "3_main_2_snack"})
		if err != nil {
			t.Fatal(err)
		}
		if len(res.Metrics) != 6 { // macro summary + 5 slots
			t.Fatalf("expected 6 metrics, got %d", len(res.Metrics))
		}
	})
}
