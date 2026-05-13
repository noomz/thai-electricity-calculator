# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/).

## [0.2.0] — 2026-05-13

### Added

- **MEA support.** Tariffs now keyed by utility (PEA or MEA). Both utilities
  share ERC-set energy rates, but MEA's low-voltage small-business service
  charge (33.29 THB/mo) differs from PEA's (46.16 THB/mo), and the medium /
  low voltage threshold differs (MEA 12 kV vs PEA 22 kV).
- Two new golden fixtures (`07_mea_smallbiz_1000kwh.json`,
  `08_mea_smallbiz_tou.json`) demonstrating utility differentiation.

### Changed (breaking)

- `Calculator.CalculateNormal(utility, tariffID, kwh, year, month)` —
  now requires `utility` as the first argument. Same for `CalculateTOU` and
  `Tariff` / `ListTariffs` accessors.
- JS API: `calculateNormal(utility, tariffId, kwh, year, month)` etc.
- `Result` struct gains a `Utility` / `utility` field.
- Data schema bumped to `2.0.0` — tariffs nested under `utilities.{PEA,MEA}`.

### Migration from 0.1.0

```diff
-c.CalculateNormal("1.1.1", 50, 2569, 5)
+c.CalculateNormal(tec.UtilityPEA, "1.1.1", 50, 2569, 5)
```

```diff
-calculateNormal('1.1.1', 50, 2569, 5)
+calculateNormal('PEA', '1.1.1', 50, 2569, 5)
```

## [0.1.0] — 2026-05-13

### Added

- Initial release with Go and JavaScript implementations.
- Canonical regulatory data in `data/` (ERC tariffs, Ft history).
- Tariff schedules supported:
  - 1.1.1 — Residential (progressive, base ≤150 kWh/mo)
  - 1.1.2 — Residential (progressive, base >150 kWh/mo)
  - 2.1.1 — Small Business (22-33 kV, flat)
  - 2.1.2 — Small Business (<22 kV, progressive)
  - 2.2.1 — Small Business TOU (22-33 kV)
  - 2.2.2 — Small Business TOU (<22 kV)
- Ft fuel-adjustment history from BE 2565/01 through BE 2569/08.
- Time-of-Use classification (Asia/Bangkok, Mon-Fri 09:00-22:00 peak).
- 6 cross-language golden test fixtures.
- Go: 12 tests passing. JS: 14 tests passing.

### Known limitations

- Public-holiday TOU classification not modelled (treats holidays as weekdays).
- Type 1.2 residential TOU not yet implemented.
- Types 3-8 (medium / large / specific business / government / agricultural / temporary) not yet implemented.
- 3% government discount and free-tier ≤50 kWh benefit not applied.
- Power factor charge, demand charge, minimum charge not modelled.
