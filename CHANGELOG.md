# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/).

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
