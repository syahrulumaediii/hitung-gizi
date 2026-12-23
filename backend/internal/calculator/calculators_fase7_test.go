package calculator_test

import (
	"testing"

	"hitung-gizi-api/internal/calculator/kebutuhan"
	"hitung-gizi-api/internal/calculator/menu"
)

func TestFase7Calculators(t *testing.T) {
	t.Run("keb-balita-eer-and-ftt", func(t *testing.T) {
		c := kebutuhan.NewKebutuhanBalita()
		res, err := c.Calculate(map[string]any{
			"gender": "male", "birth_date": "2024-12-23", "measure_date": "2026-12-23",
			"weight_kg": 12.2, "height_cm": 87.8, "method": "eer", "fluid_mode": "calc",
		})
		if err != nil {
			t.Fatal(err)
		}
		if res.HeroValue == "" || len(res.Metrics) < 5 {
			t.Fatalf("expected rich EER + fluid output, got %+v", res)
		}
	})

	t.Run("keb-balita-akg", func(t *testing.T) {
		c := kebutuhan.NewKebutuhanBalita()
		res, err := c.Calculate(map[string]any{"age_group": "1_3_thn", "calc_mode": "akg"})
		if err != nil {
			t.Fatal(err)
		}
		if res.Metrics[0].Value != 1350.0 {
			t.Fatalf("expected 1350 kcal, got %v", res.Metrics[0].Value)
		}
	})

	t.Run("keb-anak-remaja-akg", func(t *testing.T) {
		c := kebutuhan.NewKebutuhanAnakRemaja()
		res, err := c.Calculate(map[string]any{"gender": "male", "age_group": "13_15_thn", "calc_mode": "akg"})
		if err != nil {
			t.Fatal(err)
		}
		if res.Metrics[0].Value != 2400.0 {
			t.Fatalf("expected 2400 kcal, got %v", res.Metrics[0].Value)
		}
	})

	t.Run("resep-enteral-blender", func(t *testing.T) {
		c := menu.NewResepEnteralBlender()
		res, err := c.Calculate(map[string]any{
			"profile": "tinggi_protein", "target_kcal": 1500.0, "total_volume_ml": 1500.0, "feeds_per_day": 6.0,
		})
		if err != nil {
			t.Fatal(err)
		}
		if len(res.Metrics) < 5 {
			t.Fatalf("expected ingredient metrics, got %d", len(res.Metrics))
		}
	})
}
