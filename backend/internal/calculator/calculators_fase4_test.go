package calculator_test

import (
	"testing"

	"hitung-gizi-api/internal/calculator/antropometri"
	"hitung-gizi-api/internal/calculator/asupan"
	"hitung-gizi-api/internal/calculator/kebutuhan"
	"hitung-gizi-api/internal/calculator/klinis"
	"hitung-gizi-api/internal/calculator/skrining"
)

func TestFase4Calculators(t *testing.T) {
	t.Run("perubahan-bb", func(t *testing.T) {
		c := antropometri.NewPerubahanBB()
		res, err := c.Calculate(map[string]any{"initial_weight_kg": 80.0, "current_weight_kg": 74.0, "duration_months": 1.0})
		if err != nil {
			t.Fatal(err)
		}
		if res.Summary.Status != "danger" {
			t.Fatalf("expected danger for 7.5%% loss in 1 month, got %s", res.Summary.Status)
		}
	})

	t.Run("estimasi-tb", func(t *testing.T) {
		c := antropometri.NewEstimasiTB()
		res, err := c.Calculate(map[string]any{"gender": "male", "age_yr": 40.0, "method": "knee_height", "value_cm": 52.0})
		if err != nil {
			t.Fatal(err)
		}
		// 64.19 - 0.04*40 + 2.02*52 = 167.63 -> 167.6
		if res.Metrics[0].Value != 167.6 {
			t.Fatalf("expected 167.6, got %v", res.Metrics[0].Value)
		}
	})

	t.Run("koreksi-edema-asites", func(t *testing.T) {
		c := antropometri.NewKoreksiEdemaAsites()
		res, err := c.Calculate(map[string]any{"current_weight_kg": 70.0, "edema_grade": "moderate", "ascites_grade": "minimal"})
		if err != nil {
			t.Fatal(err)
		}
		if res.Metrics[0].Value != 62.8 {
			t.Fatalf("expected dry weight 62.8, got %v", res.Metrics[0].Value)
		}
	})

	t.Run("keb-cairan", func(t *testing.T) {
		c := kebutuhan.NewKebutuhanCairan()
		res, err := c.Calculate(map[string]any{"weight_kg": 25.0, "method": "holliday_segar", "fever_c": 37.0})
		if err != nil {
			t.Fatal(err)
		}
		// 1500 + 5*20 = 1600
		if res.Metrics[0].Value != 1600.0 {
			t.Fatalf("expected 1600 mL, got %v", res.Metrics[0].Value)
		}
	})

	t.Run("skrining-must", func(t *testing.T) {
		c := skrining.NewMUST()
		res, err := c.Calculate(map[string]any{"bmi_score": "18_5_20", "weight_loss_score": "5_10", "acute_effect": "no"})
		if err != nil {
			t.Fatal(err)
		}
		if res.Metrics[0].Value != 2 || res.Summary.Status != "danger" {
			t.Fatalf("expected MUST score 2 / danger, got %v / %s", res.Metrics[0].Value, res.Summary.Status)
		}
	})

	t.Run("skrining-mna-sf", func(t *testing.T) {
		c := skrining.NewMNASF()
		res, err := c.Calculate(map[string]any{
			"food_intake":  "none",
			"weight_loss":  "none",
			"mobility":     "outdoor",
			"stress_acute": "no",
			"neuropsych":   "none",
			"bmi_or_cc":    "gte_23",
		})
		if err != nil {
			t.Fatal(err)
		}
		if res.Metrics[0].Value != 14 || res.Summary.Status != "normal" {
			t.Fatalf("expected MNA-SF 14 / normal, got %v / %s", res.Metrics[0].Value, res.Summary.Status)
		}
	})

	t.Run("egfr-ckd-epi-2021", func(t *testing.T) {
		c := klinis.NewEGFRKreatinin()
		res, err := c.Calculate(map[string]any{"gender": "male", "age_yr": 50.0, "creatinine_mg_dl": 1.0, "formula": "ckd_epi_2021"})
		if err != nil {
			t.Fatal(err)
		}
		egfr, ok := res.Metrics[0].Value.(float64)
		if !ok || egfr < 85 || egfr > 95 {
			t.Fatalf("expected eGFR ~90, got %v", res.Metrics[0].Value)
		}
	})

	t.Run("kalkulator-enteral", func(t *testing.T) {
		c := klinis.NewKalkulatorEnteral()
		res, err := c.Calculate(map[string]any{"target_kcal": 1800.0, "kcal_per_ml": 1.5, "feeds_per_day": 6.0})
		if err != nil {
			t.Fatal(err)
		}
		if res.Metrics[0].Value != 1200.0 || res.Metrics[1].Value != 200.0 {
			t.Fatalf("expected 1200 mL total / 200 mL per feed, got %v / %v", res.Metrics[0].Value, res.Metrics[1].Value)
		}
	})

	t.Run("persen-asupan", func(t *testing.T) {
		c := asupan.NewPersenAsupan()
		res, err := c.Calculate(map[string]any{"actual_energy": 1600.0, "target_energy": 2000.0})
		if err != nil {
			t.Fatal(err)
		}
		if res.Metrics[0].Value != 80.0 || res.Summary.Status != "normal" {
			t.Fatalf("expected 80%% normal, got %v / %s", res.Metrics[0].Value, res.Summary.Status)
		}
	})
}
