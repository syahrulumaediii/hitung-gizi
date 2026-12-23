package calculator_test

import (
	"testing"

	"hitung-gizi-api/internal/calculator/antropometri"
	"hitung-gizi-api/internal/calculator/asupan"
	"hitung-gizi-api/internal/calculator/kebutuhan"
	"hitung-gizi-api/internal/calculator/skrining"
)

func TestFase6Calculators(t *testing.T) {
	t.Run("sg-ibu-hamil", func(t *testing.T) {
		c := antropometri.NewStatusGiziIbuHamil()
		res, err := c.Calculate(map[string]any{
			"pre_weight_kg": 52.0, "current_weight_kg": 58.0, "height_cm": 158.0,
			"gest_age_wk": 24.0, "lila_cm": 22.0,
		})
		if err != nil {
			t.Fatal(err)
		}
		if res.Summary.Status != "danger" {
			t.Fatalf("expected danger for KEK LiLA <23.5, got %s", res.Summary.Status)
		}
	})

	t.Run("keb-bumil-busui", func(t *testing.T) {
		c := kebutuhan.NewKebutuhanBumilBusui()
		res, err := c.Calculate(map[string]any{
			"age_yr": 27.0, "weight_kg": 55.0, "height_cm": 160.0, "phase": "hamil_t2", "activity_factor": 1.375,
		})
		if err != nil {
			t.Fatal(err)
		}
		if res.Metrics[0].Value == 0 {
			t.Fatal("expected non-zero energy")
		}
	})

	t.Run("asesmen-glim", func(t *testing.T) {
		c := skrining.NewGLIM()
		res, err := c.Calculate(map[string]any{
			"pheno_weight": "severe", "pheno_bmi": "none", "pheno_muscle": "none",
			"etio_intake": "yes", "etio_inflam": "no",
		})
		if err != nil {
			t.Fatal(err)
		}
		if res.Summary.Status != "danger" {
			t.Fatalf("expected danger (Stage 2), got %s", res.Summary.Status)
		}
	})

	t.Run("estimasi-bb-all-formulas", func(t *testing.T) {
		c := antropometri.NewEstimasiBB()
		// Cattermole: 4 * 28 - 50 = 62
		r1, err := c.Calculate(map[string]any{"method": "cattermole", "lila_cm": 28.0})
		if err != nil || r1.Metrics[0].Value != 62.0 {
			t.Fatalf("cattermole expected 62.0, got %v (%v)", r1.Metrics[0].Value, err)
		}
		// Crandall male: -93.2 + 3.29*30 + 0.43*170 = 78.6
		r2, err := c.Calculate(map[string]any{"method": "crandall", "gender": "male", "lila_cm": 30.0, "height_cm": 170.0})
		if err != nil || r2.Metrics[0].Value != 78.6 {
			t.Fatalf("crandall expected 78.6, got %v (%v)", r2.Metrics[0].Value, err)
		}
		// Mulyasari male: 2.863*28 - 0 - 14.533 = 65.631 -> 65.6
		r3, err := c.Calculate(map[string]any{"method": "mulyasari", "gender": "male", "lila_cm": 28.0})
		if err != nil || r3.Metrics[0].Value != 65.6 {
			t.Fatalf("mulyasari expected 65.6, got %v (%v)", r3.Metrics[0].Value, err)
		}
		// Katherina female: 2.8*28 + 1.2*48 - 1.25*1 - 75.1 = 59.65 -> 59.7
		r4, err := c.Calculate(map[string]any{"method": "katherina", "gender": "female", "lila_cm": 28.0, "knee_height_cm": 48.0})
		if err != nil || r4.Metrics[0].Value != 59.7 {
			t.Fatalf("katherina expected 59.7, got %v (%v)", r4.Metrics[0].Value, err)
		}
	})

	t.Run("porsi-penukar-dbmp", func(t *testing.T) {
		c := asupan.NewPorsiPenukarDBMP()
		res, err := c.Calculate(map[string]any{"kh": 4.0, "hewani_sedang": 2.0, "minyak": 2.0})
		if err != nil {
			t.Fatal(err)
		}
		// 4*175 + 2*75 + 2*50 = 700 + 150 + 100 = 950
		if res.Metrics[0].Value != 950.0 {
			t.Fatalf("expected 950 kcal, got %v", res.Metrics[0].Value)
		}
	})
}
