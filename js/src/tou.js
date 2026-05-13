import { tariffsFile } from './data.js';

const schedule = tariffsFile.tou_schedule;

/**
 * Returns true when the given Date falls within the PEA/MEA TOU peak window
 * (Mon-Fri 09:00-22:00 Asia/Bangkok). Public holidays are NOT detected.
 * @param {Date} date
 */
export function isPeak(date) {
  const fmt = new Intl.DateTimeFormat('en-US', {
    timeZone: schedule.timezone,
    weekday: 'short',
    hour: '2-digit',
    hour12: false,
  });
  const parts = fmt.formatToParts(date);
  const weekday = parts.find(p => p.type === 'weekday').value;
  const hour = parseInt(parts.find(p => p.type === 'hour').value, 10);

  const map = { Sun: 0, Mon: 1, Tue: 2, Wed: 3, Thu: 4, Fri: 5, Sat: 6 };
  const dow = map[weekday];
  if (!schedule.peak.weekdays.includes(dow)) return false;
  return hour >= schedule.peak.hour_start && hour < schedule.peak.hour_end_exclusive;
}
