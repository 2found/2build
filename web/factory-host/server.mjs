/* A second host for the factory UI that is not the dashboard. It serves the
   bundle the way Soot serves a mini app (2agent, internal/feature/miniapps/
   bundle.go): sandboxed, from its own folder, with no connections. */
import { createServer } from 'node:http';
import { readFile } from 'node:fs/promises';
import { extname, join, normalize, sep } from 'node:path';
import { fileURLToPath } from 'node:url';
import { transformWithEsbuild } from 'vite';

const PORT = 3421;
const ORIGIN = `http://127.0.0.1:${PORT}`;
const here = fileURLToPath(new URL('.', import.meta.url));
const frame = join(here, '..', 'dist-frame');
const unit = join(here, '..', 'src', 'factory');
const folder = `${ORIGIN}/frame/`;

export const CSP = `sandbox allow-scripts; default-src ${folder}; img-src ${folder} data: blob:; media-src blob:; connect-src 'none'; form-action 'none'; base-uri 'none'; frame-ancestors 'self' tauri: http://tauri.localhost`;

const TYPES = { '.html': 'text/html; charset=utf-8', '.js': 'text/javascript; charset=utf-8', '.mjs': 'text/javascript; charset=utf-8', '.css': 'text/css; charset=utf-8', '.webp': 'image/webp' };
/* the host page is not sandboxed: it needs the unit's fixtures, compiled as it asks */
const PAGE = { '/': 'index.html', '/host.js': 'host.js', '/host.css': 'host.css' };
const SOURCE = { '/fixtures.js': 'fixtures.ts', '/contract': 'contract.ts' };

async function answer(path) {
  if (PAGE[path]) return { body: await readFile(join(here, PAGE[path])), type: TYPES[extname(PAGE[path])] };
  if (SOURCE[path]) {
    const file = join(unit, SOURCE[path]);
    const { code } = await transformWithEsbuild(await readFile(file, 'utf8'), file, { sourcemap: false });
    return { body: code, type: TYPES['.js'] };
  }
  if (path.startsWith('/frame/')) {
    const file = normalize(join(frame, path.slice('/frame/'.length) || 'index.html'));
    if (!file.startsWith(frame + sep)) return null;
    return { body: await readFile(file), type: TYPES[extname(file)] ?? 'application/octet-stream', bundle: true };
  }
  return null;
}

createServer(async (req, res) => {
  const path = new URL(req.url, ORIGIN).pathname;
  let out = null;
  try { out = await answer(path); } catch (e) { if (e.code !== 'ENOENT' && e.code !== 'EISDIR') console.error(e); }
  const headers = { 'X-Content-Type-Options': 'nosniff', 'Cache-Control': 'no-store, no-transform', 'Referrer-Policy': 'no-referrer', 'X-DNS-Prefetch-Control': 'off' };
  if (path.startsWith('/frame/')) headers['Content-Security-Policy'] = CSP;
  if (path.startsWith('/frame/') && req.headers.origin === 'null') Object.assign(headers, { 'Access-Control-Allow-Origin': 'null', Vary: 'Origin' });
  const status = out ? 200 : 404;
  res.writeHead(status, { ...headers, 'Content-Type': out?.type ?? 'text/plain' });
  res.end(out?.body ?? 'not found');
  console.log(`${req.method} ${path} ${status}`);
}).listen(PORT, '127.0.0.1', () => console.log(`factory host on ${ORIGIN}/`));
