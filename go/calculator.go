// Package tec provides Thai electricity bill calculations based on official
// ERC (Energy Regulatory Commission) tariff notifications. Data is embedded at
// build time from internal/data/*.json.
package tec

import "fmt"

type Calculator struct {
	vat     float64
	tariffs map[string]Tariff
	tou     TOUSchedule
	ft      *ftFile
}

// New returns a Calculator backed by the embedded ERC tariff and FT data.
func New() (*Calculator, error) {
	tf, err := loadTariffs()
	if err != nil {
		return nil, err
	}
	ft, err := loadFTHistory()
	if err != nil {
		return nil, err
	}
	return &Calculator{
		vat:     tf.VAT,
		tariffs: tf.Tariffs,
		tou:     tf.TOU,
		ft:      ft,
	}, nil
}

// Tariff returns the tariff entry for the given PEA tariff ID (e.g. "1.1.1",
// "2.2.2"). The boolean is false when the ID is unknown.
func (c *Calculator) Tariff(id string) (Tariff, bool) {
	t, ok := c.tariffs[id]
	return t, ok
}

// ListTariffs returns all known tariff IDs.
func (c *Calculator) ListTariffs() []string {
	out := make([]string, 0, len(c.tariffs))
	for k := range c.tariffs {
		out = append(out, k)
	}
	return out
}

// FT returns the fuel adjustment value in THB/kWh for the given month.
// yearBE is Buddhist Era (CE + 543). isResidential selects the residential
// rate when a dual rate exists for that period.
func (c *Calculator) FT(yearBE, month int, isResidential bool) (float64, bool) {
	return c.lookupFT(yearBE, month, isResidential)
}

// CalculateNormal computes the bill for a non-TOU (progressive or flat) tariff.
//
//	tariffID  — e.g. "1.1.1", "2.1.2"
//	kwh       — total consumption in kWh for the billing period
//	yearBE    — Buddhist Era year (e.g. 2569 for 2026 CE)
//	month     — 1..12
func (c *Calculator) CalculateNormal(tariffID string, kwh float64, yearBE, month int) (*Result, error) {
	t, ok := c.tariffs[tariffID]
	if !ok {
		return nil, fmt.Errorf("unknown tariff %q", tariffID)
	}
	if t.Metering != "energy_only" {
		return nil, fmt.Errorf("tariff %q is %s metering; use CalculateTOU", tariffID, t.Metering)
	}
	if kwh < 0 {
		return nil, fmt.Errorf("kwh must be >= 0")
	}

	energy := computeProgressive(kwh, t.EnergyBrackets)
	ft, _ := c.lookupFT(yearBE, month, t.Category == "residential")
	ftCharge := kwh * ft
	base := energy + t.ServiceCharge
	preVAT := base + ftCharge
	vat := preVAT * c.vat
	total := preVAT + vat

	return &Result{
		TariffID:       tariffID,
		YearBE:         yearBE,
		Month:          month,
		UnitsKWh:       kwh,
		EnergyCharge:   energy,
		ServiceCharge:  t.ServiceCharge,
		FTCharge:       ftCharge,
		Base:           base,
		SubtotalPreVAT: preVAT,
		VAT:            vat,
		Total:          total,
		TotalRounded:   round2(total),
	}, nil
}

// CalculateTOU computes the bill for a TOU tariff given peak / off-peak /
// holiday kWh splits. Holiday units bill at the off-peak rate per PEA schedule.
func (c *Calculator) CalculateTOU(tariffID string, peakKWh, offKWh, holidayKWh float64, yearBE, month int) (*Result, error) {
	t, ok := c.tariffs[tariffID]
	if !ok {
		return nil, fmt.Errorf("unknown tariff %q", tariffID)
	}
	if t.Metering != "tou" || t.TOURates == nil {
		return nil, fmt.Errorf("tariff %q is not TOU; use CalculateNormal", tariffID)
	}
	if peakKWh < 0 || offKWh < 0 || holidayKWh < 0 {
		return nil, fmt.Errorf("kwh values must be >= 0")
	}

	energy := peakKWh*t.TOURates.Peak +
		offKWh*t.TOURates.OffPeak +
		holidayKWh*t.TOURates.Holiday
	totalKWh := peakKWh + offKWh + holidayKWh
	ft, _ := c.lookupFT(yearBE, month, t.Category == "residential")
	ftCharge := totalKWh * ft
	base := energy + t.ServiceCharge
	preVAT := base + ftCharge
	vat := preVAT * c.vat
	total := preVAT + vat

	return &Result{
		TariffID:       tariffID,
		YearBE:         yearBE,
		Month:          month,
		UnitsKWh:       totalKWh,
		EnergyCharge:   energy,
		ServiceCharge:  t.ServiceCharge,
		FTCharge:       ftCharge,
		Base:           base,
		SubtotalPreVAT: preVAT,
		VAT:            vat,
		Total:          total,
		TotalRounded:   round2(total),
	}, nil
}

// computeProgressive walks the bracket ladder, filling each tier in turn.
// A nil ToKWh marks the open-ended top bracket.
func computeProgressive(kwh float64, brackets []Bracket) float64 {
	if len(brackets) == 0 || kwh <= 0 {
		return 0
	}
	var total, prevBoundary float64
	remaining := kwh
	for _, b := range brackets {
		var size float64
		if b.ToKWh == nil {
			size = remaining
		} else {
			size = *b.ToKWh - prevBoundary
			if size > remaining {
				size = remaining
			}
		}
		if size <= 0 {
			continue
		}
		total += size * b.RateTHB
		remaining -= size
		if b.ToKWh != nil {
			prevBoundary = *b.ToKWh
		}
		if remaining <= 0 {
			break
		}
	}
	return total
}
