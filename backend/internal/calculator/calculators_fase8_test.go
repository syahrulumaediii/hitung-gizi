package calculator_test

import (
	"testing"

	"hitung-gizi-api/internal/calculator/antropometri"
)

func TestFase8WHOCalculators(t *testing.T) {
	t.Run("sg-balita-newborn-median", func(t *testing.T) {
		c := antropometri.NewStatusGiziBalita()
		// Boy, newborn (0 days), median weight 3.3464 kg, length 49.9 cm -> Z ~ 0.00
		res, err := c.Calculate(map[string]any{
			"gender":       "male",
			"birth_date":   "2026-01-01",
			"measure_date": "2026-01-01",
			"weight_kg":    3.35,
			"height_cm":    49.9,
			"measure_pos":  "auto",
		})
		if err != nil {
			t.Fatal(err)
		}
		if res.Summary.Status != "normal" {
			t.Fatalf("expected normal for newborn median, got %s (%s)", res.Summary.Status, res.Summary.Headline)
		}
	})

	t.Run("sg-anak-remaja-10yr", func(t *testing.T) {
		c := antropometri.NewStatusGiziAnakRemaja()
		res, err := c.Calculate(map[string]any{
			"gender":       "female",
			"birth_date":   "2016-01-01",
			"measure_date": "2026-01-01",
			"weight_kg":    31.9,
			"height_cm":    138.6,
		})
		if err != nil {
			t.Fatal(err)
		}
		if res.Summary.Status != "normal" {
			t.Fatalf("expected normal for 10yo median, got %s (%s)", res.Summary.Status, res.Summary.Headline)
		}
	})

	t.Run("usia-tinggi-bbi-anak", func(t *testing.T) {
		c := antropometri.NewUsiaTinggiBBIAnak()
		res, err := c.Calculate(map[string]any{
			"gender":     "male",
			"age_months": 24.0,
			"weight_kg":  12.2,
			"height_cm":  87.8,
		})
		if err != nil {
			t.Fatal(err)
		}
		if res.Summary.Status != "normal" {
			t.Fatalf("expected normal at median 24mo, got %s (%s)", res.Summary.Status, res.Summary.Headline)
		}
	})
}
