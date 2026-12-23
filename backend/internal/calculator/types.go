package calculator

type Summary struct {
	Headline string `json:"headline"`
	Status   string `json:"status"` // "normal" | "warning" | "danger" | "info"
}

type Metric struct {
	Key            string `json:"key"`
	Label          string `json:"label"`
	Value          any    `json:"value"`
	Unit           string `json:"unit,omitempty"`
	Interpretation string `json:"interpretation,omitempty"`
}

type ComparisonRow struct {
	Name       string `json:"name"`
	Population string `json:"population"`
	Badge      string `json:"badge,omitempty"`
	Note       string `json:"note,omitempty"`
	Result     string `json:"result"`
	IsSelected bool   `json:"is_selected"`
}

type ComparisonTable struct {
	Title   string          `json:"title"`
	Summary string          `json:"summary"`
	Rows    []ComparisonRow `json:"rows"`
}

type CalcResult struct {
	Slug       string           `json:"slug"`
	Summary    Summary          `json:"summary"`
	HeroLabel  string           `json:"hero_label,omitempty"`
	HeroSub    string           `json:"hero_sub,omitempty"`
	HeroValue  string           `json:"hero_value,omitempty"`
	Warnings   []string         `json:"warnings,omitempty"`
	Comparison *ComparisonTable `json:"comparison,omitempty"`
	Metrics    []Metric         `json:"metrics"`
	Steps      []string         `json:"steps"`
	References []string         `json:"references"`
	CopyText   string           `json:"copy_text"`
	ChartData  any              `json:"chart_data,omitempty"`
}

// Calculator defines the contract for every nutrition calculator plugin.
type Calculator interface {
	Slug() string
	Validate(inputs map[string]any) error
	Calculate(inputs map[string]any) (CalcResult, error)
}
