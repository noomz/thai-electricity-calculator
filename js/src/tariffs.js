import { tariffsFile } from './data.js';

export const VAT_RATE = tariffsFile.vat;

export function getTariff(id) {
  return tariffsFile.tariffs[id] ?? null;
}

export function listTariffs() {
  return Object.keys(tariffsFile.tariffs);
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
