import assert from 'node:assert/strict';
import { execFileSync } from 'node:child_process';
import { copyFileSync, mkdirSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import test from 'node:test';

const fixture = [
  '---', 'slug: first', 'order: 1', 'title: "Try: Dayeye"', 'summary: A test',
  '---', '```prompt', 'First', 'Second', '```', 'Introduction',
  '## Start', 'Open [the site](https://dayeye.dev/)', 'and run `eye dev`.', '',
  '- One', '- Two', '', '1. Check', '2. Stop', '', '> A note', '',
  '```prompt', 'Choose <style>', '```',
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
  const { title, sections } = chapters[0].en;
  assert.equal(title, 'Try: Dayeye');
  assert.equal('prompts' in chapters[0].en, false);
  assert.deepEqual(sections[0], { heading: '', blocks: [
    { kind: 'prompt', text: 'First\nSecond' },
    { kind: 'p', text: 'Introduction' },
  ] });
  assert.equal(sections[1].heading, 'Start');
  assert.deepEqual(sections[1].blocks, [
    { kind: 'p', text: 'Open [the site](https://dayeye.dev/) and run `eye dev`.' },
    { kind: 'ul', items: ['One', 'Two'] },
    { kind: 'ol', items: ['Check', 'Stop'] },
    { kind: 'blockquote', text: 'A note' },
    { kind: 'prompt', text: 'Choose <style>' },
    { kind: 'code', lang: 'sh', text: '## A shell comment\neye version' },
  ]);

  const chapter = join(root, 'docs/ja/first.md');
  writeFileSync(chapter, fixture.replace('First', 'Edited'));
  assert.throws(() => sync('--check'), /Run node scripts/);
  for (const [change, expected] of [
    [fixture.replace('order: 1', 'order: 2'), /invalid chapter order/],
    [fixture.replace('slug: first', 'slug: wrong'), /Slug must match/],
    [fixture.replace('A test', '""'), /Missing title/],
    [fixture.replace('First\nSecond', ''), /empty code block/],
    [fixture.replaceAll('```prompt', '```text'), /Missing inline prompt/],
    [fixture.replace('A test', 'A test\nprompts:'), /Unexpected field/],
    [fixture.replace('A test', 'A test\ntitle: Duplicate'), /Unexpected field/],
    [fixture.split('```prompt')[0], /Empty body/],
    [fixture.slice(0, -3), /Unclosed/],
  ]) {
    writeFileSync(chapter, change);
    assert.throws(() => sync(), expected);
  }

  writeFileSync(chapter, fixture);
  const second = join(root, 'docs/ja/second.md');
  writeFileSync(second, fixture.replace('slug: first', 'slug: second').replace('order: 1', 'order: 2'));
  assert.throws(() => sync(), /Japanese chapter order differs/);
});
