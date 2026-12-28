import { readdir, readFile, writeFile } from 'node:fs/promises';
import assert from 'node:assert/strict';

const docs = new URL('../docs/', import.meta.url);
const target = new URL('../templates/default/client/dev/guide.json', import.meta.url);

// The guide uses a small YAML subset: single-line fields and literal prompt blocks.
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
  let prompts;
  let i = 0;
  while (i < lines.length) {
    const line = lines[i++].trimEnd();
    if (!line) continue;
    if (line === 'prompts:') {
      assert(!prompts, 'Duplicate prompts field');
      prompts = [];
      while (i < lines.length && lines[i].startsWith('  - ')) {
        const title = lines[i++].match(/^  - title: (.+)$/);
        assert(title && lines[i]?.trimEnd() === '    prompt: |', 'Expected title and literal prompt');
        i++;
        const body = [];
        while (i < lines.length && (!lines[i].trim() || lines[i].startsWith('      '))) {
          body.push(lines[i++].slice(6));
        }
        const card = { title: scalar(title[1]), prompt: body.join('\n').trimEnd() };
        assert(card.title.trim() && card.prompt.trim(), 'Empty prompt or prompt title');
        prompts.push(card);
      }
      continue;
    }
    const field = line.match(/^(slug|order|title|summary): (.+)$/);
    assert(field && !Object.hasOwn(fields, field[1]), 'Unexpected field: ' + line);
    fields[field[1]] = scalar(field[2]);
  }
  assert(fields.title?.trim() && fields.summary?.trim() && prompts?.length, 'Missing title, summary or prompts');
  assert(/^[1-9]\d*$/.test(fields.order), 'Expected a positive order');
  const { slug, order, title, summary } = fields;
  return { slug, order: Number(order), title, summary, prompts };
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
      result.push({ heading: line.slice(3).trim(), blocks });
      continue;
    }
    assert(blocks, 'Start the chapter with a ## heading');
    const fence = line.match(/^```([\w+-]*)$/);
    if (fence) {
      const code = [];
      while (i < lines.length && lines[i].trimEnd() !== '```') code.push(lines[i++]);
      assert(i < lines.length && code.join('').trim(), 'Unclosed or empty code block');
      i++;
      blocks.push({ kind: 'pre', lang: fence[1], text: code.join('\n') });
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
  assert(result.length && result.every(s => s.heading && s.blocks.length), 'Empty body or section');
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
      const { slug, order, ...chapter } = frontmatter(lines.slice(1, end));
      assert(slug && /^[a-z0-9-]+$/.test(slug) && file === slug + '.md', 'Slug must match filename');
      chapters.push({ slug, order, content: { ...chapter, sections: sections(lines.slice(end + 1)) } });
    } catch (error) {
      throw new Error(locale + '/' + file + ': ' + error.message, { cause: error });
    }
  }
  chapters.sort((a, b) => a.order - b.order);
  assert(chapters.length && chapters.every((c, i) => c.order === i + 1), locale + ': invalid chapter order');
  return chapters;
}

const [en, zh, ja] = await Promise.all(['en', 'zh', 'ja'].map(readLocale));
const outline = chapters => chapters.map(({ slug, order }) => ({ slug, order }));
assert.deepEqual(outline(zh), outline(en), 'Chinese chapter order differs');
assert.deepEqual(outline(ja), outline(en), 'Japanese chapter order differs');
const chapters = en.map(({ slug, order, content }, i) => ({
  slug, order, en: content, zh: zh[i].content, ja: ja[i].content,
}));
const json = JSON.stringify({ chapters }, null, 2) + '\n';
if (process.argv.includes('--check')) {
  if (json !== await readFile(target, 'utf8')) throw Error('Run node scripts/sync-guide.mjs');
} else {
  await writeFile(target, json);
}
