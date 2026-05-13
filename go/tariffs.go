package tec

import (
	"embed"
	"encoding/json"
	"fmt"
)

//go:embed internal/data/tariffs.json internal/data/ft-history.json
var dataFS embed.FS

type tariffsFile struct {
	VAT     float64           `json:"vat"`
	Tariffs map[string]Tariff `json:"tariffs"`
	TOU     TOUSchedule       `json:"tou_schedule"`
}

func loadTariffs() (*tariffsFile, error) {
	b, err := dataFS.ReadFile("internal/data/tariffs.json")
	if err != nil {
		return nil, fmt.Errorf("read tariffs.json: %w", err)
	}
	var t tariffsFile
	if err := json.Unmarshal(b, &t); err != nil {
		return nil, fmt.Errorf("parse tariffs.json: %w", err)
	}
	return &t, nil
}
