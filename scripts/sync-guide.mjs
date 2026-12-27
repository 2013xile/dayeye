import { readFile, writeFile } from 'node:fs/promises';

const source = await readFile(new URL('../docs/guide.json', import.meta.url));
const target = new URL('../templates/default/client/dev/guide.json', import.meta.url);
if (process.argv.includes('--check')) {
  if (!source.equals(await readFile(target))) throw Error('Run node scripts/sync-guide.mjs');
} else {
  await writeFile(target, source);
}
