package calculator_test

import (
	"testing"

	"hitung-gizi-api/internal/calculator/antropometri"
	"hitung-gizi-api/internal/calculator/kebutuhan"
	"hitung-gizi-api/internal/calculator/skrining"
)

func TestStatusGiziDewasa(t *testing.T) {
	c := antropometri.NewStatusGiziDewasa()

	inputs := map[string]any{
		"gender":    "male",
		"weight_kg": 72.5,
		"height_cm": 170.0,
	}
	if err := c.Validate(inputs); err != nil {
		t.Fatalf("unexpected validation error: %v", err)
	}
	res, err := c.Calculate(inputs)
	if err != nil {
		t.Fatalf("unexpected calc error: %v", err)
	}
	if res.Metrics[0].Value != 25.1 {
		t.Fatalf("expected BMI 25.1, got %v", res.Metrics[0].Value)
	}
	if res.Summary.Status != "warning" {
		t.Fatalf("expected status warning, got %s", res.Summary.Status)
	}

	// Invalid height should fail validation
	if err := c.Validate(map[string]any{"gender": "male", "weight_kg": 70.0, "height_cm": 0.0}); err == nil {
		t.Fatal("expected validation error for height_cm = 0")
	}
}

func TestKebutuhanGiziDewasa(t *testing.T) {
	c := kebutuhan.NewKebutuhanGiziDewasa()

	inputs := map[string]any{
		"gender":          "female",
		"age_yr":          25.0,
		"weight_kg":       55.0,
		"height_cm":       160.0,
		"method":          "mifflin",
		"activity_factor": 1.375,
		"stress_factor":   1.0,
		"protein_mode":    "g_per_kg",
		"protein_value":   1.0,
		"fat_pct":         25.0,
	}
	if err := c.Validate(inputs); err != nil {
		t.Fatalf("unexpected validation error: %v", err)
	}
	res, err := c.Calculate(inputs)
	if err != nil {
		t.Fatalf("unexpected calc error: %v", err)
	}
	// BMR = 10*55 + 6.25*160 - 5*25 - 161 = 1264; TEE = 1264 * 1.375 = 1738
	if res.Metrics[0].Value != 1264.0 {
		t.Fatalf("expected BMR 1264, got %v", res.Metrics[0].Value)
	}
	if res.Metrics[1].Value != 1738.0 {
		t.Fatalf("expected Energy 1738, got %v", res.Metrics[1].Value)
	}

	// PERKENI DM (male 170cm -> BBI 63kg; basal = 30*63 = 1890; +10% act = 2079)
	rPerkeni, err := c.Calculate(map[string]any{
		"gender": "male", "age_yr": 35.0, "weight_kg": 63.0, "height_cm": 170.0,
		"method": "perkeni_dm", "perkeni_act_pct": 0.10, "perkeni_stress_pct": 0.0,
	})
	if err != nil || rPerkeni.Metrics[1].Value != 2079.0 {
		t.Fatalf("perkeni expected 2079, got %v (%v)", rPerkeni.Metrics[1].Value, err)
	}

	// Penn State 2003b
	rPS, err := c.Calculate(map[string]any{
		"gender": "male", "age_yr": 45.0, "weight_kg": 70.0, "height_cm": 170.0,
		"method": "penn_state", "ve_l_min": 8.0, "tmax_c": 37.5,
	})
	if err != nil || rPS.HeroValue == "" {
		t.Fatalf("penn_state failed: %v", err)
	}
}

func TestSkriningMST(t *testing.T) {
	c := skrining.NewMST()

	inputs := map[string]any{
		"weight_loss":   "6_10_kg",
		"poor_appetite": "yes",
	}
	if err := c.Validate(inputs); err != nil {
		t.Fatalf("unexpected validation error: %v", err)
	}
	res, err := c.Calculate(inputs)
	if err != nil {
		t.Fatalf("unexpected calc error: %v", err)
	}
	if res.Metrics[0].Value != 3 {
		t.Fatalf("expected MST score 3, got %v", res.Metrics[0].Value)
	}
	if res.Summary.Status != "danger" {
		t.Fatalf("expected danger status for score 3, got %s", res.Summary.Status)
	}
}
