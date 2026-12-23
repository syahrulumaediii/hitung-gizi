package data

import (
	"bufio"
	"embed"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"sync"
)

//go:embed who/*.txt
var whoFS embed.FS

// LMS holds one Box-Cox LMS parameter row.
type LMS struct {
	X float64
	L float64
	M float64
	S float64
}

type tableKey struct {
	table string
	sex   string // "male" or "female"
}

var (
	whoOnce   sync.Once
	whoErr    error
	whoTables map[tableKey][]LMS
)

func loadWHO() error {
	whoOnce.Do(func() {
		whoTables = make(map[tableKey][]LMS)
		files := []struct {
			name string
			path string
		}{
			{"wfa_0_5", "who/weianthro.txt"},
			{"lhfa_0_5", "who/lenanthro.txt"},
			{"wfl_0_2", "who/wflanthro.txt"},
			{"wfh_2_5", "who/wfhanthro.txt"},
			{"bfa_0_5", "who/bmianthro.txt"},
			{"hcfa_0_5", "who/hcanthro.txt"},
			{"acfa_0_5", "who/acanthro.txt"},
			{"bfa_5_19", "who/bfawho2007.txt"},
			{"hfa_5_19", "who/hfawho2007.txt"},
			{"wfa_5_10", "who/wfawho2007.txt"},
		}
		for _, f := range files {
			if err := parseWHOFile(f.name, f.path); err != nil {
				whoErr = fmt.Errorf("load %s: %w", f.path, err)
				return
			}
		}
		for k := range whoTables {
			sort.Slice(whoTables[k], func(i, j int) bool {
				return whoTables[k][i].X < whoTables[k][j].X
			})
		}
	})
	return whoErr
}

func parseWHOFile(tableName, path string) error {
	file, err := whoFS.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	firstLine := true
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		if firstLine {
			firstLine = false
			continue // skip header
		}
		parts := strings.Fields(line)
		if len(parts) < 5 {
			continue
		}
		sexCode := parts[0]
		sex := "male"
		if sexCode == "2" {
			sex = "female"
		} else if sexCode != "1" {
			continue
		}
		x, err := strconv.ParseFloat(parts[1], 64)
		if err != nil {
			continue
		}
		l, err := strconv.ParseFloat(parts[2], 64)
		if err != nil {
			continue
		}
		m, err := strconv.ParseFloat(parts[3], 64)
		if err != nil {
			continue
		}
		s, err := strconv.ParseFloat(parts[4], 64)
		if err != nil {
			continue
		}
		key := tableKey{table: tableName, sex: sex}
		whoTables[key] = append(whoTables[key], LMS{X: x, L: l, M: m, S: s})
	}
	return scanner.Err()
}

// LookupLMS returns interpolated L, M, S for a given table, sex, and x value.
func LookupLMS(table, sex string, x float64) (LMS, error) {
	if err := loadWHO(); err != nil {
		return LMS{}, err
	}
	rows, ok := whoTables[tableKey{table: table, sex: sex}]
	if !ok || len(rows) == 0 {
		return LMS{}, fmt.Errorf("WHO table %q (%s) not found", table, sex)
	}
	minX := rows[0].X
	maxX := rows[len(rows)-1].X
	if x < minX-1e-9 || x > maxX+1e-9 {
		return LMS{}, fmt.Errorf("nilai %.1f di luar rentang WHO %s (%.1f–%.1f)", x, table, minX, maxX)
	}
	if x <= minX {
		return rows[0], nil
	}
	if x >= maxX {
		return rows[len(rows)-1], nil
	}

	idx := sort.Search(len(rows), func(i int) bool { return rows[i].X >= x })
	hi := rows[idx]
	if math.Abs(hi.X-x) < 1e-9 {
		return hi, nil
	}
	lo := rows[idx-1]
	frac := (x - lo.X) / (hi.X - lo.X)
	return LMS{
		X: x,
		L: lo.L + frac*(hi.L-lo.L),
		M: lo.M + frac*(hi.M-lo.M),
		S: lo.S + frac*(hi.S-lo.S),
	}, nil
}

// FindXForMedian finds x where median M equals targetM (used for Height-Age lookup).
func FindXForMedian(table, sex string, targetM float64) (float64, bool, error) {
	if err := loadWHO(); err != nil {
		return 0, false, err
	}
	rows, ok := whoTables[tableKey{table: table, sex: sex}]
	if !ok || len(rows) == 0 {
		return 0, false, fmt.Errorf("WHO table %q (%s) not found", table, sex)
	}
	if targetM <= rows[0].M {
		return rows[0].X, false, nil
	}
	if targetM >= rows[len(rows)-1].M {
		return rows[len(rows)-1].X, false, nil
	}
	for i := 1; i < len(rows); i++ {
		if targetM >= rows[i-1].M && targetM <= rows[i].M {
			span := rows[i].M - rows[i-1].M
			if span == 0 {
				return rows[i].X, true, nil
			}
			frac := (targetM - rows[i-1].M) / span
			return rows[i-1].X + frac*(rows[i].X-rows[i-1].X), true, nil
		}
	}
	return rows[len(rows)-1].X, false, nil
}

// ComputeZScore calculates WHO LMS Z-score with optional restricted SD tail correction for |Z| > 3.
func ComputeZScore(y float64, lms LMS, restrictTail bool) float64 {
	var z float64
	if math.Abs(lms.L) < 1e-9 {
		z = math.Log(y/lms.M) / lms.S
	} else {
		z = (math.Pow(y/lms.M, lms.L) - 1.0) / (lms.L * lms.S)
	}

	if !restrictTail {
		return z
	}
	if z > 3.0 {
		sd3pos := valueAtZ(lms, 3.0)
		sd2pos := valueAtZ(lms, 2.0)
		sd23pos := sd3pos - sd2pos
		if sd23pos > 0 {
			return 3.0 + (y-sd3pos)/sd23pos
		}
	} else if z < -3.0 {
		sd3neg := valueAtZ(lms, -3.0)
		sd2neg := valueAtZ(lms, -2.0)
		sd23neg := sd2neg - sd3neg
		if sd23neg > 0 {
			return -3.0 + (y-sd3neg)/sd23neg
		}
	}
	return z
}

func valueAtZ(lms LMS, z float64) float64 {
	if math.Abs(lms.L) < 1e-9 {
		return lms.M * math.Exp(lms.S*z)
	}
	return lms.M * math.Pow(1.0+lms.L*lms.S*z, 1.0/lms.L)
}
