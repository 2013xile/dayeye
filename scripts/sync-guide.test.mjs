import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { copyFileSync, mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import test from 'node:test';

const fixture = [
  '---', 'slug: first', 'order: 1', 'title: "Try: Dayeye"', 'summary: A test',
  'prompts:', '  - title: Help', '    prompt: |', '      First', '      Second', '---',
  '## Start', 'Open [the site](https://dayeye.dev/)', 'and run `eye dev`.', '',
  '- One', '- Two', '', '1. Check', '2. Stop', '', '> A note', '',
  '```sh', '## A shell comment', 'eye version', '```',
].join('\n');

test('compile the guide and detect drift or invalid translations', t => {
  const root = mkdtempSync(join(tmpdir(), 'dayeye-guide-'));
  t.after(() => rmSync(root, { recursive: true, force: true }));
  const target = join(root, 'templates/default/client/dev');
  mkdirSync(target, { recursive: true });
  mkdirSync(join(root, 'scripts'));
  copyFileSync(new URL('./sync-guide.mjs', import.meta.url), join(root, 'scripts/sync-guide.mjs'));
  const sync = (...args) => execFileSync(process.execPath, ['scripts/sync-guide.mjs', ...args], {
    cwd: root, stdio: 'pipe',
  });
  for (const lang of ['ja', 'en', 'zh']) {
    const dir = join(root, 'docs', lang);
    mkdirSync(dir, { recursive: true });
    writeFileSync(join(dir, 'first.md'), fixture);
  }
  sync();
  sync('--check');
  const { chapters } = JSON.parse(readFileSync(join(target, 'guide.json'), 'utf8'));
  const { title, prompts, sections } = chapters[0].en;
  assert.equal(title, 'Try: Dayeye');
  assert.equal(prompts[0].prompt, 'First\nSecond');
  assert.deepEqual(sections[0].blocks, [
    { kind: 'p', text: 'Open [the site](https://dayeye.dev/) and run `eye dev`.' },
    { kind: 'ul', items: ['One', 'Two'] },
    { kind: 'ol', items: ['Check', 'Stop'] },
    { kind: 'blockquote', text: 'A note' },
    { kind: 'pre', lang: 'sh', text: '## A shell comment\neye version' },
  ]);

  const chapter = join(root, 'docs/ja/first.md');
  writeFileSync(chapter, fixture.replace('First', 'Edited'));
  assert.throws(() => sync('--check'), /Run node scripts/);
  for (const [change, expected] of [
    [fixture.replace('order: 1', 'order: 2'), /invalid chapter order/],
    [fixture.replace('slug: first', 'slug: wrong'), /Slug must match/],
    [fixture.replace('A test', '""'), /Missing title/],
    [fixture.replace('      First\n      Second', ''), /Empty prompt/],
    [fixture.split('## Start')[0], /Empty body/],
    [fixture.slice(0, -3), /Unclosed/],
  ]) {
    writeFileSync(chapter, change);
    assert.throws(() => sync(), expected);
  }
});
