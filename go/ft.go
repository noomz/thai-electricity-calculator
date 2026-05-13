package tec

import (
	"encoding/json"
	"fmt"
)

type ftEntry struct {
	YearBE             int      `json:"year_be"`
	Month              int      `json:"month"`
	FT                 float64  `json:"ft"`
	FTNonResidential   *float64 `json:"ft_non_residential,omitempty"`
}

type ftFile struct {
	History []ftEntry `json:"history"`
}

func loadFTHistory() (*ftFile, error) {
	b, err := dataFS.ReadFile("internal/data/ft-history.json")
	if err != nil {
		return nil, fmt.Errorf("read ft-history.json: %w", err)
	}
	var f ftFile
	if err := json.Unmarshal(b, &f); err != nil {
		return nil, fmt.Errorf("parse ft-history.json: %w", err)
	}
	return &f, nil
}

// lookupFT returns the FT value in THB/kWh for the given Buddhist Era year and
// month. If isResidential is false and a non-residential override exists for
// that month, it is preferred.
func (c *Calculator) lookupFT(yearBE, month int, isResidential bool) (float64, bool) {
	for _, e := range c.ft.History {
		if e.YearBE == yearBE && e.Month == month {
			if !isResidential && e.FTNonResidential != nil {
				return *e.FTNonResidential / 100.0, true
			}
			return e.FT / 100.0, true
		}
	}
	return 0, false
}
