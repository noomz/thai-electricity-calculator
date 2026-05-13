# thai-electricity-calculator

Thai electricity bill calculator — implements official ERC tariff schedules,
quarterly Ft fuel adjustments, VAT, and Time-of-Use classification.

Multi-language project. Initial implementations: **Go** and **JavaScript**.
Single canonical data source at `data/` shared across all language bindings.

> **Independent open-source project.** Not affiliated with PEA, MEA, ERC, or
> any Thai government body. See [`NOTICE.md`](NOTICE.md).

## Status

| language | status | tests |
|----------|--------|-------|
| Go       | v0.2.0 | 17 / 17 |
| JS       | v0.2.0 | 19 / 19 |
| Python   | planned | — |
| Rust     | planned | — |
| Dart     | planned | — |

Supported utilities: **PEA** (provincial) and **MEA** (Bangkok metropolitan).
Both utilities share the same ERC-set energy rates; service charges differ
slightly for low-voltage small-business tariffs.

## What it computes

Given a PEA tariff ID, kWh, and a (Buddhist Era) year+month:

```
energy  = progressive-bracket-sum OR TOU-split
base    = energy + service charge
ft      = kWh × Ft for that month
pre-VAT = base + Ft
total   = pre-VAT × 1.07
```

## Tariff types in v0.1.0

- **1.1.1** Residential (≤150 kWh/mo base, progressive)
- **1.1.2** Residential (>150 kWh/mo base, progressive)
- **2.1.1** Small business 22-33 kV (flat)
- **2.1.2** Small business <22 kV (progressive)
- **2.2.1** Small business TOU 22-33 kV (peak / off-peak)
- **2.2.2** Small business TOU <22 kV (peak / off-peak)

See [`docs/tariffs.md`](docs/tariffs.md) for rate tables.

## Repository layout

```
.
├── data/                         canonical regulatory data (CC0-1.0)
│   ├── tariffs.json
│   └── ft-history.json
├── docs/                         human-readable docs
│   ├── tariffs.md
│   └── tou-schedule.md
├── tests/golden/                 cross-language fixtures
│   ├── 01_residential_50kwh.json
│   ├── 02_residential_25kwh.json
│   ├── 03_residential_500kwh.json
│   ├── 04_smallbiz_1000kwh.json
│   ├── 05_smallbiz_tou_300peak_700off.json
│   └── 06_residential_zero.json
├── go/                           Go implementation
├── js/                           JavaScript implementation
├── Makefile                      sync-data, test, fmt targets
├── NOTICE.md                     legal basis + disclaimer
├── LICENSE                       MIT (code) + CC0-1.0 (data)
└── CHANGELOG.md
```

## Quick start — Go

```bash
go get github.com/noomz/thai-electricity-calculator/go
```

```go
package main

import (
    "fmt"
    tec "github.com/noomz/thai-electricity-calculator/go"
)

func main() {
    c, _ := tec.New()

    // Residential 50 kWh on PEA, May 2026 BE (= 2569)
    r, _ := c.CalculateNormal(tec.UtilityPEA, "1.1.1", 50, 2569, 5)
    fmt.Printf("Total: %.2f THB\n", r.TotalRounded)
    // Total: 179.95 THB

    // TOU small business <22 kV on PEA
    r2, _ := c.CalculateTOU(tec.UtilityPEA, "2.2.2", 300, 700, 0, 2569, 5)
    fmt.Printf("TOU total: %.2f THB\n", r2.TotalRounded)
    // TOU total: 4059.31 THB

    // Same usage on MEA — service charge differs (33.29 vs 46.16)
    r3, _ := c.CalculateNormal(tec.UtilityMEA, "2.1.2", 1000, 2569, 5)
    fmt.Printf("MEA small biz: %.2f THB\n", r3.TotalRounded)
    // MEA small biz: 4698.71 THB
}
```

## Quick start — JavaScript

```bash
npm install @noomz/thai-electricity-calculator
```

```js
import { calculateNormal, calculateTOU } from '@noomz/thai-electricity-calculator';

const r = calculateNormal('PEA', '1.1.1', 50, 2569, 5);
console.log(`Total: ${r.total_rounded_thb.toFixed(2)} THB`);
// Total: 179.95 THB

const r2 = calculateTOU('PEA', '2.2.2',
  { peakKWh: 300, offPeakKWh: 700, holidayKWh: 0 },
  2569, 5);
console.log(`TOU total: ${r2.total_rounded_thb.toFixed(2)} THB`);
// TOU total: 4059.31 THB

// MEA equivalent — same energy rates, different service charge
const r3 = calculateNormal('MEA', '2.1.2', 1000, 2569, 5);
console.log(`MEA small biz: ${r3.total_rounded_thb.toFixed(2)} THB`);
// MEA small biz: 4698.71 THB
```

## Testing

```bash
make test          # Go + JS
make test-go
make test-js
```

All implementations must pass the same `tests/golden/*.json` fixtures within
**1 satang (0.01 THB) tolerance** on every billable component.

## Contributing a new language binding

1. Create a top-level directory (e.g. `python/`, `rust/`, `dart/`).
2. Copy or read from `data/tariffs.json` and `data/ft-history.json` — they
   are the **single source of truth**.
3. Implement the same shape of result object documented in `tests/golden/README.md`.
4. Add a test harness that loads every fixture from `tests/golden/*.json` and
   asserts each component within 0.01 THB.
5. Run `make sync-data` whenever the canonical data changes (`Ft` updates
   roughly quarterly).
6. Update `README.md` status table.

## Rounding policy

Intermediate values are kept in full double precision. The final total is
rounded to 2 decimals using **half-away-from-zero**. This matches the rule
PEA's bill estimator uses for displayed totals. Per-component intermediate
rounding (PEA's internal `Round()` of each line item) is not replicated — the
difference is bounded by ≤2 satang per bill and never compounds.

## Limitations

- No Thai public-holiday awareness in TOU classification (over-counts peak ~1.2%/yr).
- 3% Cabinet-mandated discount and ≤50 kWh free-tier benefit not modelled.
- Demand charge, power factor, and minimum charge not modelled.
- Medium/large/specific-business/government/agricultural/temporary tariffs not yet implemented.

See [`CHANGELOG.md`](CHANGELOG.md) for the full known-limitations list.

## License

- **Code** (everything in `go/`, `js/`, `Makefile`, tests, docs): MIT.
- **Data** (`data/*.json` and mirrors): CC0-1.0 — regulatory facts in the public
  domain per Thai Copyright Act §7(3).

See [`LICENSE`](LICENSE) and [`NOTICE.md`](NOTICE.md).
