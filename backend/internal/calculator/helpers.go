package calculator

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Round rounds a float64 to the specified number of decimal places.
func Round(val float64, decimals int) float64 {
	factor := math.Pow(10, float64(decimals))
	return math.Round(val*factor) / factor
}

// SafeDiv divides a by b, returning an error on zero or non-finite result.
func SafeDiv(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("division by zero")
	}
	res := a / b
	if math.IsNaN(res) || math.IsInf(res, 0) {
		return 0, fmt.Errorf("invalid numeric result")
	}
	return res, nil
}

// GetFloat reads a required numeric input from a generic JSON map.
func GetFloat(inputs map[string]any, key string) (float64, error) {
	raw, exists := inputs[key]
	if !exists || raw == nil {
		return 0, fmt.Errorf("%s is required", key)
	}
	return parseFloat(raw, key)
}

// GetOptionalFloat reads an optional numeric input, returning fallback if omitted/nil/empty.
func GetOptionalFloat(inputs map[string]any, key string, fallback float64) (float64, error) {
	raw, exists := inputs[key]
	if !exists || raw == nil {
		return fallback, nil
	}
	if s, ok := raw.(string); ok && strings.TrimSpace(s) == "" {
		return fallback, nil
	}
	return parseFloat(raw, key)
}

// GetOptionalFloatOrZero reads an optional numeric input, returning 0 on missing/error.
func GetOptionalFloatOrZero(inputs map[string]any, key string) float64 {
	v, err := GetOptionalFloat(inputs, key, 0)
	if err != nil {
		return 0
	}
	return v
}

func parseFloat(raw any, key string) (float64, error) {
	switch v := raw.(type) {
	case float64:
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return 0, fmt.Errorf("%s must be a finite number", key)
		}
		return v, nil
	case int:
		return float64(v), nil
	case string:
		parsed, err := strconv.ParseFloat(strings.TrimSpace(v), 64)
		if err != nil || math.IsNaN(parsed) || math.IsInf(parsed, 0) {
			return 0, fmt.Errorf("%s must be a valid number", key)
		}
		return parsed, nil
	default:
		return 0, fmt.Errorf("%s must be a number", key)
	}
}

// GetString reads a required string input.
func GetString(inputs map[string]any, key string) (string, error) {
	raw, exists := inputs[key]
	if !exists || raw == nil {
		return "", fmt.Errorf("%s is required", key)
	}
	s, ok := raw.(string)
	if !ok {
		return "", fmt.Errorf("%s must be a string", key)
	}
	s = strings.TrimSpace(s)
	if s == "" {
		return "", fmt.Errorf("%s is required", key)
	}
	return s, nil
}

// GetOptionalString reads an optional string input with fallback.
func GetOptionalString(inputs map[string]any, key, fallback string) string {
	raw, exists := inputs[key]
	if !exists || raw == nil {
		return fallback
	}
	if s, ok := raw.(string); ok && strings.TrimSpace(s) != "" {
		return strings.TrimSpace(s)
	}
	return fallback
}

// ValidateRange checks inclusive numeric boundaries.
func ValidateRange(key string, val, min, max float64) error {
	if val < min || val > max {
		return fmt.Errorf("%s must be between %.1f and %.1f", key, min, max)
	}
	return nil
}

// ModifiedBrocaBBI computes Indonesian Modified Broca ideal body weight (kg).
func ModifiedBrocaBBI(gender string, heightCm float64) float64 {
	base := heightCm - 100
	if (gender == "male" && heightCm < 160) || (gender == "female" && heightCm < 150) {
		return base
	}
	return 0.9 * base
}

// AdjustedBodyWeight computes adjusted weight used for overweight/obese energy calculations.
func AdjustedBodyWeight(actualKg, bbiKg float64) float64 {
	return bbiKg + 0.25*(actualKg-bbiKg)
}
