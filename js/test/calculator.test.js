import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync, readdirSync } from 'node:fs';
import { join, dirname } from 'node:path';
import { fileURLToPath } from 'node:url';
import {
  calculateNormal,
  calculateTOU,
  lookupFT,
  isPeak,
  listUtilities,
  getTariff,
  UTILITY_PEA,
  UTILITY_MEA,
} from '../src/index.js';

const here = dirname(fileURLToPath(import.meta.url));
const goldenDir = join(here, '..', '..', 'tests', 'golden');
const TOLERANCE = 0.01;

function near(got, want, label) {
  assert.ok(
    Math.abs(got - want) <= TOLERANCE,
    `${label}: got ${got.toFixed(6)} want ${want.toFixed(6)} (diff ${(got - want).toFixed(6)})`,
  );
}

const fixtures = readdirSync(goldenDir).filter(
  f => f.endsWith('.json') && !f.startsWith('README'),
);

for (const file of fixtures) {
  test(`golden ${file}`, () => {
    const g = JSON.parse(readFileSync(join(goldenDir, file), 'utf-8'));
    const i = g.input;
    assert.ok(i.utility, `fixture ${file} missing utility`);
    const got = i.tou_input
      ? calculateTOU(i.utility, i.tariff, {
          peakKWh: i.tou_input.peak_kwh,
          offPeakKWh: i.tou_input.off_peak_kwh,
          holidayKWh: i.tou_input.holiday_kwh,
        }, i.year_be, i.month)
      : calculateNormal(i.utility, i.tariff, i.units_kwh, i.year_be, i.month);

    near(got.energy_charge_thb, g.expected.energy_charge_thb, 'energy');
    near(got.service_charge_thb, g.expected.service_charge_thb, 'service');
    near(got.ft_charge_thb, g.expected.ft_charge_thb, 'ft');
    near(got.base_thb, g.expected.base_thb, 'base');
    near(got.subtotal_pre_vat_thb, g.expected.subtotal_pre_vat_thb, 'preVAT');
    near(got.vat_thb, g.expected.vat_thb, 'vat');
    near(got.total_thb, g.expected.total_thb, 'total');
    near(got.total_rounded_thb, g.expected.total_rounded_thb, 'rounded');
  });
}

test('listUtilities returns PEA and MEA', () => {
  const utils = listUtilities().sort();
  assert.deepEqual(utils, ['MEA', 'PEA']);
});

test('service charge diff — PEA 2.1.2 = 46.16, MEA 2.1.2 = 33.29', () => {
  assert.equal(getTariff(UTILITY_PEA, '2.1.2').service_charge_thb_per_month, 46.16);
  assert.equal(getTariff(UTILITY_MEA, '2.1.2').service_charge_thb_per_month, 33.29);
});

test('FT lookup residential May 2026 BE 2569', () => {
  const ft = lookupFT(2569, 5, true);
  assert.ok(Math.abs(ft - 0.1623) < 1e-9, `got ${ft}`);
});

test('FT non-residential override BE 2566/2', () => {
  const ft = lookupFT(2566, 2, false);
  assert.ok(Math.abs(ft - 1.5492) < 1e-9, `got ${ft}`);
});

test('FT unknown month returns null', () => {
  assert.equal(lookupFT(2570, 1, true), null);
});

test('TOU classification — Wed 10:00 Thai = peak', () => {
  const t = new Date(Date.UTC(2026, 4, 13, 3, 0, 0));
  assert.equal(isPeak(t), true);
});

test('TOU classification — Wed 22:00 Thai = off (boundary exclusive)', () => {
  const t = new Date(Date.UTC(2026, 4, 13, 15, 0, 0));
  assert.equal(isPeak(t), false);
});

test('TOU classification — Sat 14:00 Thai = off (weekend)', () => {
  const t = new Date(Date.UTC(2026, 4, 9, 7, 0, 0));
  assert.equal(isPeak(t), false);
});

test('unknown utility rejected', () => {
  assert.throws(() => calculateNormal('EGAT', '1.1.1', 100, 2569, 5), /unknown tariff/);
});

test('unknown tariff rejected', () => {
  assert.throws(() => calculateNormal(UTILITY_PEA, '999.9.9', 100, 2569, 5), /unknown tariff/);
});

test('TOU on normal tariff rejected', () => {
  assert.throws(() => calculateTOU(UTILITY_PEA, '1.1.1', { peakKWh: 100 }, 2569, 5), /not TOU/);
});
