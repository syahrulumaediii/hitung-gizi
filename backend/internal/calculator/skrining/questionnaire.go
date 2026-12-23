package skrining

import (
	"fmt"

	"hitung-gizi-api/internal/calculator"
)

// ScoreThreshold maps a total score range [Min, Max] to a clinical interpretation.
type ScoreThreshold struct {
	Min            int
	Max            int
	Label          string
	Status         string // "normal" | "warning" | "danger" | "info"
	Recommendation string
}

// QuestionItem defines one scored question in a questionnaire calculator.
type QuestionItem struct {
	Key    string
	Label  string
	Scores map[string]int
}

// QuestionnaireConfig configures any score-based screening tool without duplicating code.
type QuestionnaireConfig struct {
	Slug       string
	Name       string
	Questions  []QuestionItem
	Thresholds []ScoreThreshold
	References []string
}

type QuestionnaireCalculator struct {
	cfg QuestionnaireConfig
}

func NewQuestionnaire(cfg QuestionnaireConfig) *QuestionnaireCalculator {
	return &QuestionnaireCalculator{cfg: cfg}
}

func (c *QuestionnaireCalculator) Slug() string {
	return c.cfg.Slug
}

func (c *QuestionnaireCalculator) Validate(inputs map[string]any) error {
	for _, q := range c.cfg.Questions {
		val, err := calculator.GetString(inputs, q.Key)
		if err != nil {
			return err
		}
		if _, ok := q.Scores[val]; !ok {
			return fmt.Errorf("invalid option %q for %s", val, q.Key)
		}
	}
	return nil
}

func (c *QuestionnaireCalculator) Calculate(inputs map[string]any) (calculator.CalcResult, error) {
	total := 0
	steps := make([]string, 0, len(c.cfg.Questions)+1)

	for _, q := range c.cfg.Questions {
		val, _ := calculator.GetString(inputs, q.Key)
		pts := q.Scores[val]
		total += pts
		steps = append(steps, fmt.Sprintf("%s → %d poin", q.Label, pts))
	}
	steps = append(steps, fmt.Sprintf("Total Skor = %d", total))

	matched := ScoreThreshold{
		Label:          "Tidak terklasifikasi",
		Status:         "info",
		Recommendation: "Periksa kembali jawaban skrining.",
	}
	for _, th := range c.cfg.Thresholds {
		if total >= th.Min && total <= th.Max {
			matched = th
			break
		}
	}

	return calculator.CalcResult{
		Slug: c.cfg.Slug,
		Summary: calculator.Summary{
			Headline: fmt.Sprintf("Skor %s: %d — %s", c.cfg.Name, total, matched.Label),
			Status:   matched.Status,
		},
		Metrics: []calculator.Metric{
			{Key: "total_score", Label: "Total Skor", Value: total, Interpretation: matched.Label},
			{Key: "recommendation", Label: "Tindak Lanjut", Value: matched.Recommendation},
		},
		Steps:      steps,
		References: c.cfg.References,
		CopyText:   fmt.Sprintf("%s: Skor %d (%s) — %s", c.cfg.Name, total, matched.Label, matched.Recommendation),
	}, nil
}

// NewMST creates the Malnutrition Screening Tool (MST) calculator for adults.
func NewMST() *QuestionnaireCalculator {
	return NewQuestionnaire(QuestionnaireConfig{
		Slug: "skrining-mst",
		Name: "MST",
		Questions: []QuestionItem{
			{
				Key:   "weight_loss",
				Label: "Penurunan berat badan tanpa direncanakan",
				Scores: map[string]int{
					"none":      0,
					"unsure":    2,
					"1_5_kg":    1,
					"6_10_kg":   2,
					"11_15_kg":  3,
					"over_15":   4,
					"unk_count": 2,
				},
			},
			{
				Key:   "poor_appetite",
				Label: "Asupan makan berkurang karena nafsu makan turun",
				Scores: map[string]int{
					"no":  0,
					"yes": 1,
				},
			},
		},
		Thresholds: []ScoreThreshold{
			{
				Min:            0,
				Max:            1,
				Label:          "Tidak berisiko malnutrisi",
				Status:         "normal",
				Recommendation: "Skrining ulang secara berkala (mis. setiap minggu).",
			},
			{
				Min:            2,
				Max:            5,
				Label:          "Berisiko malnutrisi",
				Status:         "danger",
				Recommendation: "Lakukan asesmen gizi lanjutan oleh dietisien / nutrisionis.",
			},
		},
		References: []string{
			"Ferguson M et al. (1999) — Development of a valid and reliable malnutrition screening tool (MST)",
		},
	})
}
