import { ftFile } from './data.js';

/**
 * Look up the FT (fuel adjustment) value for a given Buddhist Era month.
 * @param {number} yearBE   Buddhist Era year (CE + 543)
 * @param {number} month    1..12
 * @param {boolean} isResidential  selects residential FT when a dual rate exists
 * @returns {number|null}   FT in THB/kWh, or null if month unknown
 */
export function lookupFT(yearBE, month, isResidential) {
  for (const e of ftFile.history) {
    if (e.year_be === yearBE && e.month === month) {
      if (!isResidential && e.ft_non_residential !== undefined) {
        return e.ft_non_residential / 100;
      }
      return e.ft / 100;
    }
  }
  return null;
}
