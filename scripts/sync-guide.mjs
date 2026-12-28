import { readdir, readFile, writeFile } from 'node:fs/promises';
import assert from 'node:assert/strict';

const docs = new URL('../docs/', import.meta.url);
const target = new URL('../templates/default/client/dev/guide.json', import.meta.url);

// The guide uses a small YAML subset: four single-line fields.
function scalar(raw) {
  const value = raw.trim();
  if (value.startsWith('"')) return JSON.parse(value);
  if (value.startsWith("'")) {
    assert(value.endsWith("'"), 'Unclosed quoted text');
    return value.slice(1, -1).replaceAll("''", "'");
  }
  assert(!/^(?:[|>#[{&*!]|null$|~$)|:\s|\s#/.test(value), 'Quote special YAML text');
  return value;
}

function frontmatter(lines) {
  const fields = {};
  for (const line of lines) {
    if (!line.trim()) continue;
    const field = line.match(/^(slug|order|group|title|summary): (.+)$/);
    assert(field && !Object.hasOwn(fields, field[1]), 'Unexpected field: ' + line);
    fields[field[1]] = scalar(field[2]);
  }
  assert(fields.title?.trim() && fields.summary?.trim(), 'Missing title or summary');
  assert(/^[1-9]\d*$/.test(fields.order), 'Expected a positive order');
  const group = fields.group ?? 'guide';
  assert(group === 'guide' || group === 'packages', 'Invalid group: ' + group);
  const { slug, order, title, summary } = fields;
  return { slug, order: Number(order), group, title, summary };
}

// Keep inline Markdown as text. The drawer renders links and code as React nodes.
function sections(lines) {
  const result = [];
  let blocks;
  for (let i = 0; i < lines.length;) {
    const line = lines[i++].trimEnd();
    if (!line) continue;
    if (line.startsWith('## ')) {
      blocks = [];
      const heading = line.slice(3).trim();
      assert(heading, 'Empty heading');
      result.push({ heading, blocks });
      continue;
    }
    if (!blocks) {
      blocks = [];
      result.push({ heading: '', blocks });
    }
    const fence = line.match(/^```([\w+-]*)$/);
    if (fence) {
      const code = [];
      while (i < lines.length && lines[i].trimEnd() !== '```') code.push(lines[i++]);
      assert(i < lines.length && code.join('').trim(), 'Unclosed or empty code block');
      i++;
      const text = code.join('\n');
      const lang = fence[1];
      blocks.push(lang === 'prompt' ? { kind: 'prompt', text } : { kind: 'code', lang, text });
      continue;
    }
    if (line.startsWith('### ')) {
      blocks.push({ kind: 'h4', text: line.slice(4).trim() });
      continue;
    }
    assert(!/^(?:#|```)/.test(line), 'Use ## or ### headings and plain code fences');
    const marker = line.match(/^(>|[-*+]|\d+\.)\s+/);
    const text = line.slice(marker?.[0].length ?? 0).trim();
    const previous = blocks.at(-1);
    if (marker && marker[1] !== '>') {
      const kind = marker[1].endsWith('.') ? 'ol' : 'ul';
      if (previous?.kind === kind) previous.items.push(text);
      else blocks.push({ kind, items: [text] });
    } else {
      const kind = marker ? 'blockquote' : 'p';
      if (previous?.kind === kind && lines[i - 2].trim()) {
        previous.text += ' ' + text;
      } else {
        blocks.push({ kind, text });
      }
    }
  }
  assert(result.length && result.every(s => s.blocks.length), 'Empty body or section');
  assert(result.some(s => s.blocks.some(b => b.kind === 'prompt')), 'Missing inline prompt');
  return result;
}

async function readLocale(locale) {
  const dir = new URL(locale + '/', docs);
  const chapters = [];
  for (const file of (await readdir(dir)).filter(f => f.endsWith('.md')).sort()) {
    try {
      const lines = (await readFile(new URL(file, dir), 'utf8')).split(/\r?\n/);
      const end = lines.indexOf('---', 1);
      assert(lines[0] === '---' && end > 1, 'Expected YAML frontmatter');
      const { slug, order, group, ...chapter } = frontmatter(lines.slice(1, end));
      assert(slug && /^[a-z0-9-]+$/.test(slug) && file === slug + '.md', 'Slug must match filename');
      chapters.push({ slug, order, group, content: { ...chapter, sections: sections(lines.slice(end + 1)) } });
    } catch (error) {
      throw new Error(locale + '/' + file + ': ' + error.message, { cause: error });
    }
  }
  chapters.sort((a, b) => a.order - b.order);
  assert(chapters.length && chapters.every((c, i) => c.order === i + 1), locale + ': invalid chapter order');
  return chapters;
}

const [en, zh, ja] = await Promise.all(['en', 'zh', 'ja'].map(readLocale));
const outline = chapters => chapters.map(({ slug, order, group }) => ({ slug, order, group }));
assert.deepEqual(outline(zh), outline(en), 'Chinese chapter order differs');
assert.deepEqual(outline(ja), outline(en), 'Japanese chapter order differs');
const chapters = en.map(({ slug, order, group, content }, i) => ({
  slug, order, group, en: content, zh: zh[i].content, ja: ja[i].content,
}));
const json = JSON.stringify({ chapters }, null, 2) + '\n';
if (process.argv.includes('--check')) {
  if (json !== await readFile(target, 'utf8')) throw Error('Run node scripts/sync-guide.mjs');
} else {
  await writeFile(target, json);
}
