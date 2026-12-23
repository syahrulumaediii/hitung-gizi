package menu

import (
	"fmt"

	"hitung-gizi-api/internal/calculator"
)

type ResepEnteralBlender struct{}

func NewResepEnteralBlender() *ResepEnteralBlender { return &ResepEnteralBlender{} }
func (c *ResepEnteralBlender) Slug() string        { return "resep-enteral-blender" }

func (c *ResepEnteralBlender) Validate(inputs map[string]any) error {
	kcal, err := calculator.GetFloat(inputs, "target_kcal")
	if err != nil {
		return err
	}
	if err := calculator.ValidateRange("target_kcal", kcal, 300, 4000); err != nil {
		return err
	}
	vol, err := calculator.GetFloat(inputs, "total_volume_ml")
	if err != nil {
		return err
	}
	if err := calculator.ValidateRange("total_volume_ml", vol, 200, 4000); err != nil {
		return err
	}
	profile := calculator.GetOptionalString(inputs, "profile", "standar")
	switch profile {
	case "standar", "tinggi_protein", "rendah_lemak":
	default:
		return fmt.Errorf("invalid profile")
	}
	return nil
}

func (c *ResepEnteralBlender) Calculate(inputs map[string]any) (calculator.CalcResult, error) {
	targetKcal, _ := calculator.GetFloat(inputs, "target_kcal")
	targetVol, _ := calculator.GetFloat(inputs, "total_volume_ml")
	profile := calculator.GetOptionalString(inputs, "profile", "standar")
	feeds, _ := calculator.GetOptionalFloat(inputs, "feeds_per_day", 6)
	if feeds < 1 {
		feeds = 6
	}

	// Basis komposisi per 1000 kkal (bahan segar rumah tangga standar RS Indonesia)
	type ing struct {
		name string
		g    float64
		unit string
	}
	var base []ing
	var profileLabel string
	switch profile {
	case "tinggi_protein":
		profileLabel = "Tinggi Protein"
		base = []ing{
			{"Susu bubuk full cream", 60, "g"},
			{"Susu bubuk skim", 45, "g"},
			{"Putih telur rebus", 150, "g"},
			{"Tepung maizena / oat halus", 55, "g"},
			{"Gula pasir", 45, "g"},
			{"Minyak nabati (jagung/canola)", 12, "g"},
		}
	case "rendah_lemak":
		profileLabel = "Rendah Lemak"
		base = []ing{
			{"Susu bubuk skim", 80, "g"},
			{"Putih telur rebus", 100, "g"},
			{"Tepung maizena", 85, "g"},
			{"Gula pasir", 70, "g"},
			{"Minyak nabati", 5, "g"},
		}
	default:
		profileLabel = "Standar"
		base = []ing{
			{"Susu bubuk full cream", 80, "g"},
			{"Telur ayam rebus (utuh)", 55, "g"},
			{"Tepung maizena / oat halus", 60, "g"},
			{"Gula pasir", 50, "g"},
			{"Minyak nabati (jagung/canola)", 15, "g"},
		}
	}

	scale := targetKcal / 1000.0
	metrics := make([]calculator.Metric, 0, len(base)+2)
	steps := []string{
		fmt.Sprintf("Skala resep untuk %.0f kkal (%s) — total volume akhir %.0f mL (%.0f mL × %.0f× pemberian).",
			targetKcal, profileLabel, targetVol, targetVol/feeds, feeds),
	}
	copyParts := []string{fmt.Sprintf("Resep Enteral Blender %s (%.0f kkal, %.0f mL):", profileLabel, targetKcal, targetVol)}

	for _, item := range base {
		qty := calculator.Round(item.g*scale, 0)
		metrics = append(metrics, calculator.Metric{
			Key:   item.name,
			Label: item.name,
			Value: qty,
			Unit:  item.unit,
		})
		steps = append(steps, fmt.Sprintf("%s: %.0f %s", item.name, qty, item.unit))
		copyParts = append(copyParts, fmt.Sprintf("%s %.0f%s", item.name, qty, item.unit))
	}

	dens := calculator.Round(targetKcal/targetVol, 2)
	metrics = append(metrics,
		calculator.Metric{Key: "water", Label: "Air matang (tambahkan hingga volume total)", Value: calculator.Round(targetVol, 0), Unit: "mL"},
		calculator.Metric{Key: "density", Label: "Densitas Kalori", Value: dens, Unit: "kkal/mL", Interpretation: fmt.Sprintf("%.0f mL × %.0f×/hari", calculator.Round(targetVol/feeds, 0), feeds)},
	)
	steps = append(steps,
		"Cara buat: blender semua bahan matang dengan sebagian air hangat hingga halus, saring 2× dengan saringan halus/kain kasa, lalu tambahkan air matang sampai tepat mencapai volume total.",
	)

	return calculator.CalcResult{
		Slug: c.Slug(),
		Summary: calculator.Summary{
			Headline: fmt.Sprintf("Resep Enteral Blender %s — %.0f kkal (%.2f kkal/mL)", profileLabel, targetKcal, dens),
			Status:   "info",
		},
		HeroLabel: fmt.Sprintf("Formula Enteral Blender (%s)", profileLabel),
		HeroSub:   fmt.Sprintf("%.0f mL × %.0f× pemberian (%.2f kkal/mL)", calculator.Round(targetVol/feeds, 0), feeds, dens),
		HeroValue: fmt.Sprintf("%.0f kkal", targetKcal),
		Metrics:   metrics,
		Steps:     steps,
		References: []string{
			"Pedoman Formulasi Makanan Cair Rumah Sakit (Formula Blenderized Enteral)",
			"Estimasi bahan dasar — verifikasi kembali viskositas & kebutuhan elektrolit pasien.",
		},
		CopyText: joinStr(copyParts, " | "),
	}, nil
}
