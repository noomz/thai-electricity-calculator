package tec

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"
)

const tolerance = 0.01 // 1 satang

type goldenCase struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Input       struct {
		Utility  string  `json:"utility"`
		Tariff   string  `json:"tariff"`
		UnitsKWh float64 `json:"units_kwh"`
		YearBE   int     `json:"year_be"`
		Month    int     `json:"month"`
		TOUInput *struct {
			Peak    float64 `json:"peak_kwh"`
			OffPeak float64 `json:"off_peak_kwh"`
			Holiday float64 `json:"holiday_kwh"`
		} `json:"tou_input"`
	} `json:"input"`
	Expected struct {
		EnergyCharge   float64 `json:"energy_charge_thb"`
		ServiceCharge  float64 `json:"service_charge_thb"`
		FTCharge       float64 `json:"ft_charge_thb"`
		Base           float64 `json:"base_thb"`
		SubtotalPreVAT float64 `json:"subtotal_pre_vat_thb"`
		VAT            float64 `json:"vat_thb"`
		Total          float64 `json:"total_thb"`
		TotalRounded   float64 `json:"total_rounded_thb"`
	} `json:"expected"`
}

func TestGoldenFixtures(t *testing.T) {
	c, err := New()
	if err != nil {
		t.Fatalf("New(): %v", err)
	}

	root := filepath.Join("..", "tests", "golden")
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatalf("read fixtures: %v", err)
	}

	for _, e := range entries {
		if e.IsDir() || filepath.Ext(e.Name()) != ".json" {
			continue
		}
		t.Run(e.Name(), func(t *testing.T) {
			b, err := os.ReadFile(filepath.Join(root, e.Name()))
			if err != nil {
				t.Fatalf("read: %v", err)
			}
			var g goldenCase
			if err := json.Unmarshal(b, &g); err != nil {
				t.Fatalf("parse: %v", err)
			}
			if g.Input.Utility == "" {
				t.Fatalf("fixture missing utility field")
			}

			var got *Result
			if g.Input.TOUInput != nil {
				got, err = c.CalculateTOU(g.Input.Utility, g.Input.Tariff,
					g.Input.TOUInput.Peak, g.Input.TOUInput.OffPeak, g.Input.TOUInput.Holiday,
					g.Input.YearBE, g.Input.Month)
			} else {
				got, err = c.CalculateNormal(g.Input.Utility, g.Input.Tariff, g.Input.UnitsKWh, g.Input.YearBE, g.Input.Month)
			}
			if err != nil {
				t.Fatalf("calc: %v", err)
			}

			check(t, "energy", got.EnergyCharge, g.Expected.EnergyCharge)
			check(t, "service", got.ServiceCharge, g.Expected.ServiceCharge)
			check(t, "ft", got.FTCharge, g.Expected.FTCharge)
			check(t, "base", got.Base, g.Expected.Base)
			check(t, "preVAT", got.SubtotalPreVAT, g.Expected.SubtotalPreVAT)
			check(t, "vat", got.VAT, g.Expected.VAT)
			check(t, "total", got.Total, g.Expected.Total)
			check(t, "rounded", got.TotalRounded, g.Expected.TotalRounded)
		})
	}
}

func check(t *testing.T, name string, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > tolerance {
		t.Errorf("%s: got %.6f want %.6f (diff %.6f)", name, got, want, got-want)
	}
}

func TestUtilities(t *testing.T) {
	c, _ := New()
	utils := c.ListUtilities()
	if len(utils) != 2 {
		t.Errorf("expected 2 utilities, got %d", len(utils))
	}
	for _, want := range []string{UtilityPEA, UtilityMEA} {
		if _, ok := c.Utility(want); !ok {
			t.Errorf("utility %s not found", want)
		}
	}
}

func TestServiceChargeDelta(t *testing.T) {
	c, _ := New()
	pea, _ := c.Tariff(UtilityPEA, "2.1.2")
	mea, _ := c.Tariff(UtilityMEA, "2.1.2")
	if pea.ServiceCharge != 46.16 {
		t.Errorf("PEA 2.1.2 service want 46.16 got %.2f", pea.ServiceCharge)
	}
	if mea.ServiceCharge != 33.29 {
		t.Errorf("MEA 2.1.2 service want 33.29 got %.2f", mea.ServiceCharge)
	}
}

func TestFTLookup(t *testing.T) {
	c, _ := New()
	ft, ok := c.FT(2569, 5, true)
	if !ok || math.Abs(ft-0.1623) > 1e-9 {
		t.Errorf("FT(2569,5,residential) = %v, %v; want 0.1623, true", ft, ok)
	}
	if _, ok := c.FT(2570, 1, true); ok {
		t.Errorf("FT(2570,1) should be unknown")
	}
}

func TestFTNonResidentialOverride(t *testing.T) {
	c, _ := New()
	ft, ok := c.FT(2566, 2, false)
	if !ok || math.Abs(ft-1.5492) > 1e-9 {
		t.Errorf("FT(2566,2,non-residential) = %v; want 1.5492", ft)
	}
}

func TestTOUClassification(t *testing.T) {
	c, _ := New()
	bkk, _ := time.LoadLocation("Asia/Bangkok")
	cases := []struct {
		when string
		t    time.Time
		want bool
	}{
		{"Wed 10:00 Thai (peak)", time.Date(2026, 5, 13, 10, 0, 0, 0, bkk), true},
		{"Wed 22:00 Thai (boundary exclusive)", time.Date(2026, 5, 13, 22, 0, 0, 0, bkk), false},
		{"Wed 21:59 Thai (peak)", time.Date(2026, 5, 13, 21, 59, 0, 0, bkk), true},
		{"Wed 08:59 Thai (off)", time.Date(2026, 5, 13, 8, 59, 0, 0, bkk), false},
		{"Wed 09:00 Thai (peak)", time.Date(2026, 5, 13, 9, 0, 0, 0, bkk), true},
		{"Sun 14:00 Thai (off)", time.Date(2026, 5, 10, 14, 0, 0, 0, bkk), false},
		{"Sat 14:00 Thai (off)", time.Date(2026, 5, 9, 14, 0, 0, 0, bkk), false},
	}
	for _, tc := range cases {
		if got := c.IsPeak(tc.t); got != tc.want {
			t.Errorf("%s: got %v want %v", tc.when, got, tc.want)
		}
	}
}

func TestUnknownUtility(t *testing.T) {
	c, _ := New()
	if _, err := c.CalculateNormal("EGAT", "1.1.1", 100, 2569, 5); err == nil {
		t.Errorf("expected error for unknown utility")
	}
}

func TestUnknownTariff(t *testing.T) {
	c, _ := New()
	if _, err := c.CalculateNormal(UtilityPEA, "999.9.9", 100, 2569, 5); err == nil {
		t.Errorf("expected error for unknown tariff")
	}
}

func TestTOUOnNormalTariffRejected(t *testing.T) {
	c, _ := New()
	if _, err := c.CalculateTOU(UtilityPEA, "1.1.1", 100, 100, 0, 2569, 5); err == nil {
		t.Errorf("expected error using TOU on normal tariff")
	}
}
