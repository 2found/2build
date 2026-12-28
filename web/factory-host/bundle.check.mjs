/* The built bundle against a sandboxed host's limits. Run by `npm run test:frame`. */
import assert from 'node:assert/strict';
import { readdirSync, readFileSync, statSync } from 'node:fs';
import { join, relative } from 'node:path';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';
import { gzipSync } from 'node:zlib';

const dist = fileURLToPath(new URL('../dist-frame/', import.meta.url));
const walk = dir => readdirSync(dir).flatMap(name => (statSync(join(dir, name)).isDirectory() ? walk(join(dir, name)) : [join(dir, name)]));
const files = walk(dist).map(path => ({ name: relative(dist, path), bytes: readFileSync(path) }));
const text = f => f.bytes.toString('utf8');

test('has an index.html entry and few files', () => {
  assert.ok(files.some(f => f.name === 'index.html'));
  assert.ok(files.length <= 64, `${files.length} files`);
});

test('fits the size budget', () => {
  const raw = files.reduce((n, f) => n + f.bytes.length, 0);
  const gzip = files.reduce((n, f) => n + gzipSync(f.bytes).length, 0);
  console.log(`bundle: ${files.length} files, ${(raw / 1024).toFixed(1)} KiB raw, ${(gzip / 1024).toFixed(1)} KiB gzipped`);
  assert.ok(raw <= 600 * 1024, `raw ${raw}`);
  assert.ok(gzip <= 180 * 1024, `gzipped ${gzip}`);
});

test('holds nothing that reaches out or stores', () => {
  const banned = /fetch\(|XMLHttpRequest|WebSocket|EventSource|sendBeacon|localStorage|document\.cookie|data:image/;
  for (const f of files) assert.doesNotMatch(text(f), banned, f.name);
});

test('names no address but namespaces and React error pages', () => {
  const allowed = /^(http:\/\/www\.w3\.org\/|https:\/\/react\.dev\/errors\/)/;
  for (const f of files) {
    const other = (text(f).match(/(?:https?|wss?):\/\/[^\s"'`\\)]*/g) ?? []).filter(url => !allowed.test(url));
    assert.deepEqual(other, [], f.name);
    assert.doesNotMatch(text(f), /(?:src|href)=["']\/|url\(\s*["']?\//, `${f.name}: a path from the root`);
  }
});

test('has nothing inline and loads classic scripts from beside itself', () => {
  const html = text(files.find(f => f.name === 'index.html'));
  assert.doesNotMatch(html, /<style|\sstyle=|\son[a-z]+=|type="module"|crossorigin/i);
  assert.match(html, /<link\b[^>]*rel="stylesheet"[^>]*href="\.\/assets\/[^"]+\.css"/);
  for (const f of files.filter(f => f.name.endsWith('.js'))) assert.doesNotMatch(text(f), /\.fx-plate\{/, `${f.name}: styles inside the script`);
  const scripts = html.match(/<script\b[^>]*>[^]*?<\/script>/gi) ?? [];
  assert.ok(scripts.length > 0);
  for (const script of scripts) assert.match(script, /^<script defer src="\.\/assets\/[^"]+"><\/script>$/);
  for (const [, href] of html.matchAll(/<link\b[^>]*href="([^"]+)"/g)) assert.match(href, /^\.\/assets\//);
});
