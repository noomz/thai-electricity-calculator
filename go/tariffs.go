package tec

import (
	"embed"
	"encoding/json"
	"fmt"
)

//go:embed internal/data/tariffs.json internal/data/ft-history.json
var dataFS embed.FS

type VoltageThresholds struct {
	MediumKVMin float64 `json:"medium_kv_min"`
	MediumKVMax float64 `json:"medium_kv_max"`
	LowKVMax    float64 `json:"low_kv_max"`
}

type Utility struct {
	NameEN            string             `json:"name_en"`
	NameTH            string             `json:"name_th"`
	ServiceAreaEN     string             `json:"service_area_en"`
	ServiceAreaTH     string             `json:"service_area_th"`
	VoltageThresholds VoltageThresholds  `json:"voltage_thresholds"`
	Tariffs           map[string]Tariff  `json:"tariffs"`
}

type tariffsFile struct {
	VAT       float64            `json:"vat"`
	TOU       TOUSchedule        `json:"tou_schedule"`
	Utilities map[string]Utility `json:"utilities"`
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
