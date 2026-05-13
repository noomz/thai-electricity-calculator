# Golden test fixtures

Cross-language consistency tests. Every implementation MUST pass these.

## Format

```json
{
  "name": "human-readable case label",
  "description": "what scenario this represents",
  "input": {
    "tariff": "1.1.1",
    "units_kwh": 50,
    "year_be": 2569,
    "month": 5
  },
  "expected": {
    "energy_charge_thb": 151.8745,
    "service_charge_thb": 8.19,
    "ft_charge_thb": 8.115,
    "base_thb": 160.0645,
    "subtotal_pre_vat_thb": 168.1795,
    "vat_thb": 11.772565,
    "total_thb": 179.952065,
    "total_rounded_thb": 179.95
  }
}
```

## TOU cases

Use `tou_input` block instead of `units_kwh`:

```json
"tou_input": {"peak_kwh": 300, "off_peak_kwh": 700, "holiday_kwh": 0}
```

## Tolerance

Implementations should match `expected` values to within **1 satang (0.01 THB)**.
The `total_rounded_thb` value is the final bill-style number (banker's-safe 2dp round).

## Rounding rule

This library uses **half-away-from-zero** rounding at the final-output stage.
Intermediate calculations are kept in full double precision.
This differs slightly from PEA's per-component rounding but converges within ≤2 satang per bill.
