/// <reference types="vite/client" />
/* The unit must run in a sandboxed frame with no network: what it may not use. */
import { describe, expect, it } from 'vitest';

const files = import.meta.glob(['./*.{ts,tsx}', '!./*.test.{ts,tsx}', '!./testing.tsx'], { query: '?raw', import: 'default', eager: true }) as Record<string, string>;
/* Vitest hands CSS over empty, so the stylesheet is read from disk */
// @ts-expect-error the web package has no Node types
const { readFileSync } = await import('node:fs');
files['./factory.css'] = readFileSync('src/factory/factory.css', 'utf8');

const BANNED: [string, RegExp][] = [
  ['network', /\bfetch\s*\(|XMLHttpRequest|WebSocket|EventSource|sendBeacon/],
  ['storage and cookies', /localStorage|sessionStorage|indexedDB|document\.cookie/],
  ['location and history', /\blocation\s*[.[=]|\bhistory\s*\./],
  ['window listeners', /\b(window|document|globalThis)\.(addEventListener|on[a-z]+\s*=)/],
  ['viewport units', /\d(vw|vh|vmin|vmax|dvw|dvh|svw|svh|lvw|lvh)\b/],
  ['data: or remote URLs', /\bdata:[a-z]+\/|https?:\/\/|url\(\s*['"]?(?!#)/],
  ['markup strings', /dangerouslySetInnerHTML|innerHTML|insertAdjacentHTML|style="/],
];

describe('source', () => {
  it('is scanned', () => {
    expect(Object.keys(files).length).toBeGreaterThan(20);
    for (const [name, text] of Object.entries(files)) expect(text.length, name).toBeGreaterThan(50);
  });

  it.each(BANNED)('uses no %s', (_, pattern) => {
    expect(Object.entries(files).filter(([, text]) => pattern.test(text)).map(([name]) => name)).toEqual([]);
  });

  it('keeps every file under 800 lines', () => {
    for (const [name, text] of Object.entries(files)) expect(text.split('\n').length, name).toBeLessThan(800);
  });
});
