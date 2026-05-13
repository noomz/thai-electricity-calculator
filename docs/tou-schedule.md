# Time-of-Use (TOU) schedule

## Peak / Off-Peak definition (PEA standard)

| period   | days                          | hours (Asia/Bangkok) |
|----------|-------------------------------|----------------------|
| Peak     | Monday-Friday                 | 09:00 - 22:00        |
| Off-Peak | Monday-Friday                 | 00:00 - 09:00 and 22:00 - 24:00 |
| Off-Peak | Saturday, Sunday              | all 24 hours         |
| Holiday  | National public holidays      | bills at Off-Peak rate |

## Timezone notes

- All TOU classifications use **Asia/Bangkok** (UTC+7, no DST).
- The 22:00 boundary is exclusive — 21:59:59 is peak; 22:00:00 is off-peak.
- This library does not detect Thai public holidays. Holidays falling on
  weekdays will be classified as peak by `isPeak()` / `IsPeak()`.
  - Practical impact: ~16 holidays/year × 13 peak hours ≈ 1.2% over-count
    of peak hours in any given calendar year.

## Implementing holiday detection

If you need holiday-accurate classification, wrap the library's `isPeak` /
`IsPeak` function with a calendar that includes the dates from
`https://www.bot.or.th/en/financial-markets/financial-markets-holiday.html`
(Bank of Thailand publishes the official Thai holiday calendar yearly).

## TOU meter eligibility

PEA's standard residential meter does not bill by TOU. To switch to TOU
(tariff 1.2 or 2.2) the customer must request a TOU meter swap from PEA. A
one-time fee and a minimum 12-month commitment apply.

## Cost-shift heuristic

For a load running 24/7 on Type 2.2.2 (<22 kV):

```
peak hours/week     = 5 × 13 = 65    (37%)
off-peak hours/week = 168 - 65 = 103 (61%)
holiday hours/year  ≈ 16 × 24 = 384  (2%)

blended-rate proxy  ≈ 0.37 × 5.7982 + 0.63 × 2.6369
                    ≈ 3.81 THB/kWh   (before Ft + VAT)
```

For a load running only during business hours (Mon-Fri 09-22), all 65 weekly
hours fall in peak — blended rate = peak rate = 5.7982 THB/kWh.

This makes TOU favourable for **night-shift, weekend, or 24/7 background
loads**, and unfavourable for **strictly business-hours loads**.
