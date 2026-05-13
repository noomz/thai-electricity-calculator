// half-away-from-zero rounding to 2 decimal places
export function round2(x) {
  if (x >= 0) return Math.floor(x * 100 + 0.5) / 100;
  return Math.ceil(x * 100 - 0.5) / 100;
}
