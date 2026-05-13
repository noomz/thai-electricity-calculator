import { VAT_RATE, getTariff, computeProgressive } from './tariffs.js';
import { lookupFT } from './ft.js';
import { round2 } from './round.js';

/**
 * Compute a non-TOU bill (progressive or flat tariff).
 * @param {string} utility   "PEA" or "MEA"
 * @param {string} tariffId  e.g. "1.1.1", "2.1.2"
 * @param {number} kwh       total consumption in kWh
 * @param {number} yearBE    Buddhist Era year (CE + 543)
 * @param {number} month     1..12
 */
export function calculateNormal(utility, tariffId, kwh, yearBE, month) {
  const t = getTariff(utility, tariffId);
  if (!t) throw new Error(`unknown tariff: ${utility}/${tariffId}`);
  if (t.metering !== 'energy_only') {
    throw new Error(`tariff ${utility}/${tariffId} is ${t.metering}; use calculateTOU`);
  }
  if (kwh < 0) throw new Error('kwh must be >= 0');

  const isResidential = t.category === 'residential';
  const energy = computeProgressive(kwh, t.energy_brackets);
  const ft = lookupFT(yearBE, month, isResidential) ?? 0;
  const ftCharge = kwh * ft;
  const service = t.service_charge_thb_per_month;
  const base = energy + service;
  const preVAT = base + ftCharge;
  const vat = preVAT * VAT_RATE;
  const total = preVAT + vat;

  return {
    utility,
    tariff_id: tariffId,
    year_be: yearBE,
    month,
    units_kwh: kwh,
    energy_charge_thb: energy,
    service_charge_thb: service,
    ft_charge_thb: ftCharge,
    base_thb: base,
    subtotal_pre_vat_thb: preVAT,
    vat_thb: vat,
    total_thb: total,
    total_rounded_thb: round2(total),
  };
}

/**
 * Compute a TOU bill with peak / off-peak / holiday kWh splits.
 * Holiday units are billed at the off-peak rate per PEA/MEA schedule.
 */
export function calculateTOU(utility, tariffId, { peakKWh = 0, offPeakKWh = 0, holidayKWh = 0 }, yearBE, month) {
  const t = getTariff(utility, tariffId);
  if (!t) throw new Error(`unknown tariff: ${utility}/${tariffId}`);
  if (t.metering !== 'tou' || !t.tou_rates) {
    throw new Error(`tariff ${utility}/${tariffId} is not TOU; use calculateNormal`);
  }
  if (peakKWh < 0 || offPeakKWh < 0 || holidayKWh < 0) {
    throw new Error('kwh values must be >= 0');
  }

  const r = t.tou_rates;
  const isResidential = t.category === 'residential';
  const energy =
    peakKWh * r.peak_thb_per_kwh +
    offPeakKWh * r.off_peak_thb_per_kwh +
    holidayKWh * r.holiday_thb_per_kwh;
  const totalKWh = peakKWh + offPeakKWh + holidayKWh;
  const ft = lookupFT(yearBE, month, isResidential) ?? 0;
  const ftCharge = totalKWh * ft;
  const service = t.service_charge_thb_per_month;
  const base = energy + service;
  const preVAT = base + ftCharge;
  const vat = preVAT * VAT_RATE;
  const total = preVAT + vat;

  return {
    utility,
    tariff_id: tariffId,
    year_be: yearBE,
    month,
    units_kwh: totalKWh,
    energy_charge_thb: energy,
    service_charge_thb: service,
    ft_charge_thb: ftCharge,
    base_thb: base,
    subtotal_pre_vat_thb: preVAT,
    vat_thb: vat,
    total_thb: total,
    total_rounded_thb: round2(total),
  };
}
