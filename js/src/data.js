import { readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';
import { dirname, join } from 'node:path';

const here = dirname(fileURLToPath(import.meta.url));
const dataDir = join(here, '..', 'data');

export const tariffsFile = JSON.parse(
  readFileSync(join(dataDir, 'tariffs.json'), 'utf-8'),
);
export const ftFile = JSON.parse(
  readFileSync(join(dataDir, 'ft-history.json'), 'utf-8'),
);
