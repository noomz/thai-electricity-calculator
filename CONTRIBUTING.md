# Contributing

Thank you for considering a contribution. This project welcomes PRs that:

- add new language bindings (Python, Rust, Dart, Swift, Kotlin, etc.)
- update Ft values when the ERC publishes new quarterly adjustments
- add missing tariff types (1.2, 3.x, 4.x, 5.x, 6.x, 7.x, 8.x)
- improve the rounding model to match PEA's per-component rule more closely
- add Thai public-holiday detection for TOU classification

## Workflow

1. Fork the repo and create a feature branch.
2. If you change anything in `data/`, run `make sync-data` to propagate the
   change into language sub-trees.
3. If you add a new tariff or change a rate, add a fixture in
   `tests/golden/` with a hand-computed expected output.
4. Run `make test` and ensure every language's test suite passes.
5. Update `CHANGELOG.md` under a new `Unreleased` section.
6. Open a PR with a description of the change and the ERC notification or PEA
   tariff document that justifies any numerical update.

## Adding a new language binding

See the "Contributing a new language binding" section in the main `README.md`.

## Source-of-truth rule

The files in `data/` are the **only** place where numerical tariff values may
be edited. All language sub-trees must mirror — never override — these
values.

## Reporting numerical discrepancies

If your real PEA bill differs from this calculator's output by more than 1
satang per kWh, open an issue with:

- Tariff type (e.g. 1.1.1, 2.2.2)
- Billing period (CE month + year and BE year)
- Total kWh
- TOU split (if applicable)
- Expected total (from your bill)
- Actual total this calculator produced
- Link to the relevant ERC notification (if known)

Your bill is authoritative. We will reconcile against the ERC source document.
