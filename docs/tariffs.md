# Thai electricity tariff reference

All rates in this document are sourced from official ERC notifications
(ประกาศคณะกรรมการกำกับกิจการพลังงาน เรื่อง อัตราค่าไฟฟ้า) and are released as
public regulatory data under CC0-1.0 per Thai Copyright Act §7(3).

Numerical values are verified against:
- PEA's public estimator at `https://eservice.pea.co.th/EstimateBill/`
- MEA's tariff schedule at `https://www.mea.or.th/our-services/tariff-calculation/other`

## Utilities

| utility | code | service area | medium-voltage class | low-voltage class |
|---------|------|--------------|----------------------|-------------------|
| Provincial Electricity Authority (การไฟฟ้าส่วนภูมิภาค) | PEA | Outside Bangkok metro | 22-33 kV | <22 kV |
| Metropolitan Electricity Authority (การไฟฟ้านครหลวง) | MEA | Bangkok, Nonthaburi, Samut Prakan | 12-24 kV | <12 kV |

Both utilities use **identical ERC-set energy rates** for the same tariff
type. Service charges are identical for residential and medium-voltage
small business, but **differ for low-voltage small business**:

| tariff | PEA service | MEA service |
|--------|-------------|-------------|
| 2.1.2 / 2.2.2 (low-V small biz) | 46.16 | **33.29** |

## Supported tariff types (v0.1.0)

### Type 1.1 — Residential service (บ้านอยู่อาศัย)

#### 1.1.1 — Base usage ≤150 kWh/month, normal progressive

| kWh range | THB/kWh |
|-----------|---------|
| 0-15      | 2.3488  |
| 16-25     | 2.9882  |
| 26-35     | 3.2405  |
| 36-100    | 3.6237  |
| 101-150   | 3.7171  |
| 151-400   | 4.2218  |
| 401+      | 4.4217  |

Service charge: **8.19 THB/month**

#### 1.1.2 — Base usage >150 kWh/month, normal progressive

| kWh range | THB/kWh |
|-----------|---------|
| 0-150     | 3.2484  |
| 151-400   | 4.2218  |
| 401+      | 4.4217  |

Service charge: **24.62 THB/month**

### Type 2.1 — Small General Service, normal tariff (กิจการขนาดเล็ก อัตราปกติ)

#### 2.1.1 — Voltage 22-33 kV (medium voltage)

Flat rate: **3.9086 THB/kWh** for all units.
Service charge: **312.24 THB/month**.

#### 2.1.2 — Voltage <22 kV (low voltage)

| kWh range | THB/kWh |
|-----------|---------|
| 0-150     | 3.2484  |
| 151-400   | 4.2218  |
| 401+      | 4.4217  |

Service charge: **46.16 THB/month**

### Type 2.2 — Small General Service, Time-of-Use (กิจการขนาดเล็ก อัตรา TOU)

| sub-type | Voltage     | Peak THB/kWh | Off-Peak THB/kWh | Service |
|---------:|-------------|-------------:|-----------------:|--------:|
| 2.2.1    | 22-33 kV    | 5.1135       | 2.6037           | 312.24  |
| 2.2.2    | <22 kV      | 5.7982       | 2.6369           | 46.16   |

Holiday units bill at the Off-Peak rate.

## Bill assembly

```
energy  = Σ(units_in_bracket × rate_for_bracket)        for progressive
energy  = peak_kWh × peak_rate
        + off_kWh × off_peak_rate
        + holiday_kWh × off_peak_rate                   for TOU
base    = energy + service_charge
ft      = total_kWh × Ft_THB_per_kWh                    Ft varies quarterly
pre_vat = base + ft
vat     = pre_vat × 0.07
total   = pre_vat + vat
```

## Ft (Fuel Adjustment)

Set quarterly by the ERC. Stored in `data/ft-history.json` keyed by Buddhist
Era year and month. Some periods (notably BE 2566/01-04) had separate
residential vs non-residential rates; the dual rate is encoded via the optional
`ft_non_residential` field.

Current value at the time of release: **0.1623 THB/kWh** (BE 2569 month 5-8).

## VAT

7% applied to (base + Ft) per the Revenue Code.

## Not implemented

The following are recognised but out of scope for v0.1.0:

- Type 1.2 residential TOU
- Type 3 medium business (normal + TOU)
- Type 4 large business (TOD + TOU)
- Type 5 specific business
- Type 6 government / non-profit
- Type 7 water-pumping / agricultural
- Type 8 temporary
- 3% Cabinet-mandated discount on certain bills
- Free electricity benefit for residential 1.1.1 ≤50 kWh/month
- Minimum charge clauses
- Power-factor surcharge
- Demand charge (for medium / large customers)
