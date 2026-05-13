import { tariffsFile } from './data.js';

export const VAT_RATE = tariffsFile.vat;

export const UTILITY_PEA = 'PEA';
export const UTILITY_MEA = 'MEA';

export function listUtilities() {
  return Object.keys(tariffsFile.utilities);
}

export function getUtility(code) {
  return tariffsFile.utilities[code] ?? null;
}

export function getTariff(utility, id) {
  const u = tariffsFile.utilities[utility];
  if (!u) return null;
  return u.tariffs[id] ?? null;
}

export function listTariffs(utility) {
  const u = tariffsFile.utilities[utility];
  if (!u) return [];
  return Object.keys(u.tariffs);
}

/**
 * Walk a progressive bracket ladder, filling each tier in turn.
 * A bracket with `to_kwh === null` is the open-ended top tier.
 */
export function computeProgressive(kwh, brackets) {
  if (!brackets || brackets.length === 0 || kwh <= 0) return 0;
  let total = 0;
  let prevBoundary = 0;
  let remaining = kwh;
  for (const b of brackets) {
    let size;
    if (b.to_kwh === null || b.to_kwh === undefined) {
      size = remaining;
    } else {
      size = b.to_kwh - prevBoundary;
      if (size > remaining) size = remaining;
    }
    if (size <= 0) continue;
    total += size * b.rate_thb_per_kwh;
    remaining -= size;
    if (b.to_kwh !== null && b.to_kwh !== undefined) prevBoundary = b.to_kwh;
    if (remaining <= 0) break;
  }
  return total;
}
