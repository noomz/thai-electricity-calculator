// Package tec provides Thai electricity bill calculations based on official
// ERC (Energy Regulatory Commission) tariff notifications as published by the
// two distribution utilities — PEA (provincial) and MEA (Bangkok metropolitan
// area). Data is embedded at build time from internal/data/*.json.
package tec

import "fmt"

const (
	UtilityPEA = "PEA"
	UtilityMEA = "MEA"
)

type Calculator struct {
	vat       float64
	utilities map[string]Utility
	tou       TOUSchedule
	ft        *ftFile
}

// New returns a Calculator backed by the embedded ERC tariff and FT data,
// covering both PEA and MEA.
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
		vat:       tf.VAT,
		utilities: tf.Utilities,
		tou:       tf.TOU,
		ft:        ft,
	}, nil
}

// ListUtilities returns the supported utility codes ("PEA", "MEA").
func (c *Calculator) ListUtilities() []string {
	out := make([]string, 0, len(c.utilities))
	for k := range c.utilities {
		out = append(out, k)
	}
	return out
}

// Utility returns the utility metadata block.
func (c *Calculator) Utility(code string) (Utility, bool) {
	u, ok := c.utilities[code]
	return u, ok
}

// Tariff returns the tariff entry for (utility, tariffID).
func (c *Calculator) Tariff(utility, id string) (Tariff, bool) {
	u, ok := c.utilities[utility]
	if !ok {
		return Tariff{}, false
	}
	t, ok := u.Tariffs[id]
	return t, ok
}

// ListTariffs returns all tariff IDs for a given utility.
func (c *Calculator) ListTariffs(utility string) []string {
	u, ok := c.utilities[utility]
	if !ok {
		return nil
	}
	out := make([]string, 0, len(u.Tariffs))
	for k := range u.Tariffs {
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
//	utility   — "PEA" or "MEA"
//	tariffID  — e.g. "1.1.1", "2.1.2"
//	kwh       — total consumption in kWh
//	yearBE    — Buddhist Era year (e.g. 2569 for 2026 CE)
//	month     — 1..12
func (c *Calculator) CalculateNormal(utility, tariffID string, kwh float64, yearBE, month int) (*Result, error) {
	t, ok := c.Tariff(utility, tariffID)
	if !ok {
		return nil, fmt.Errorf("unknown tariff %s/%s", utility, tariffID)
	}
	if t.Metering != "energy_only" {
		return nil, fmt.Errorf("tariff %s/%s is %s metering; use CalculateTOU", utility, tariffID, t.Metering)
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
		Utility:        utility,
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
// holiday kWh splits.
func (c *Calculator) CalculateTOU(utility, tariffID string, peakKWh, offKWh, holidayKWh float64, yearBE, month int) (*Result, error) {
	t, ok := c.Tariff(utility, tariffID)
	if !ok {
		return nil, fmt.Errorf("unknown tariff %s/%s", utility, tariffID)
	}
	if t.Metering != "tou" || t.TOURates == nil {
		return nil, fmt.Errorf("tariff %s/%s is not TOU; use CalculateNormal", utility, tariffID)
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
		Utility:        utility,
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
