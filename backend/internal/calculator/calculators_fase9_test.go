package calculator_test

import (
	"testing"

	"hitung-gizi-api/internal/calculator/asupan"
	"hitung-gizi-api/internal/data"
)

func TestFase9NilaiGiziBahan(t *testing.T) {
	count, err := data.TKPICount()
	if err != nil {
		t.Fatalf("failed to load TKPI: %v", err)
	}
	if count < 500 {
		t.Fatalf("expected >=500 TKPI items, got %d", count)
	}

	c := asupan.NewNilaiGiziBahan()
	if err := c.Validate(map[string]any{"food_query": "AR001", "weight_g": 100.0}); err != nil {
		t.Fatalf("unexpected validation error: %v", err)
	}
	res, err := c.Calculate(map[string]any{"food_query": "AR001", "weight_g": 200.0})
	if err != nil {
		t.Fatalf("unexpected calc error: %v", err)
	}
	// AR001 Beras giling mentah: 357 kcal/100g -> 714 kcal for 200g
	if res.Metrics[0].Value != 714.0 {
		t.Fatalf("expected 714 kcal, got %v", res.Metrics[0].Value)
	}
}
