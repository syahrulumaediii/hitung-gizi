package data

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
)

//go:embed tkpi_seeder.json
var tkpiJSON []byte

// TKPIItem represents one Indonesian food item from TKPI (per 100g edible portion).
type TKPIItem struct {
	Code        string   `json:"kode"`
	Name        string   `json:"nama_bahan"`
	Category    string   `json:"kategori"`
	Source      string   `json:"sumber"`
	EnergyKcal  *float64 `json:"energi"`
	ProteinG    *float64 `json:"protein"`
	FatG        *float64 `json:"lemak"`
	CarbsG      *float64 `json:"karbohidrat"`
	FiberG      *float64 `json:"serat"`
	CalciumMg   *float64 `json:"kalsium"`
	IronMg      *float64 `json:"besi"`
	SodiumMg    *float64 `json:"natrium"`
	PotassiumMg *float64 `json:"kalium"`
	VitCMg      *float64 `json:"vit_c"`
	BDD         *float64 `json:"bdd"`
}

func (t TKPIItem) Val(ptr *float64, fallback float64) float64 {
	if ptr == nil {
		return fallback
	}
	return *ptr
}

var (
	tkpiOnce   sync.Once
	tkpiErr    error
	tkpiItems  []TKPIItem
	tkpiByCode map[string]TKPIItem
)

func loadTKPI() error {
	tkpiOnce.Do(func() {
		if err := json.Unmarshal(tkpiJSON, &tkpiItems); err != nil {
			tkpiErr = fmt.Errorf("parse tkpi_seeder.json: %w", err)
			return
		}
		tkpiByCode = make(map[string]TKPIItem, len(tkpiItems))
		for _, item := range tkpiItems {
			tkpiByCode[strings.ToUpper(strings.TrimSpace(item.Code))] = item
		}
	})
	return tkpiErr
}

// ListTKPI returns up to limit items matching query q (by name, code, or category).
func SearchTKPI(q string, limit int) ([]TKPIItem, error) {
	if err := loadTKPI(); err != nil {
		return nil, err
	}
	if limit <= 0 {
		limit = 20
	}
	needle := strings.ToLower(strings.TrimSpace(q))
	out := make([]TKPIItem, 0, limit)
	for _, item := range tkpiItems {
		if needle == "" ||
			strings.Contains(strings.ToLower(item.Name), needle) ||
			strings.Contains(strings.ToLower(item.Code), needle) ||
			strings.Contains(strings.ToLower(item.Category), needle) {
			out = append(out, item)
			if len(out) >= limit {
				break
			}
		}
	}
	return out, nil
}

// FindTKPI looks up a food item by exact code first, then best name match.
func FindTKPI(query string) (TKPIItem, bool, error) {
	if err := loadTKPI(); err != nil {
		return TKPIItem{}, false, err
	}
	trimmed := strings.TrimSpace(query)
	if trimmed == "" {
		return TKPIItem{}, false, nil
	}
	if item, ok := tkpiByCode[strings.ToUpper(trimmed)]; ok {
		return item, true, nil
	}
	lower := strings.ToLower(trimmed)
	for _, item := range tkpiItems {
		if strings.ToLower(item.Name) == lower {
			return item, true, nil
		}
	}
	for _, item := range tkpiItems {
		if strings.Contains(strings.ToLower(item.Name), lower) {
			return item, true, nil
		}
	}
	return TKPIItem{}, false, nil
}

// TKPICount returns total embedded TKPI items.
func TKPICount() (int, error) {
	if err := loadTKPI(); err != nil {
		return 0, err
	}
	return len(tkpiItems), nil
}
