// scripts/go-test.sh: shards cover every test, a lost test fails the run, and
// one whole suite runs at a time.
//
//   node --test scripts/go-test.test.mjs
import {test} from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import {spawn, spawnSync} from 'node:child_process';
import {once} from 'node:events';
import {fileURLToPath} from 'node:url';

const script = path.join(path.dirname(fileURLToPath(import.meta.url)), 'go-test.sh');

// A `go` on PATH whose compiled "test binary" lists TestA..TestE and runs the
// ones -test.run names. BREAK names one that dies without reporting a result.
function fixture(t) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'go-test-'));
  t.after(() => fs.rmSync(dir, {recursive: true, force: true}));
  fs.writeFileSync(path.join(dir, 'binary'), `#!/usr/bin/env bash
if [ "$1" = -test.list ]; then printf 'Test%s\\n' A B C D E; exit; fi
for arg in "$@"; do case "$arg" in -test.run=*) re="\${arg#-test.run=}";; esac; done
for name in TestA TestB TestC TestD TestE; do
  [[ "$name" =~ $re ]] || continue
  echo "$name" >> "$DIR/ran"
  if [ "$name" = "\${HOLD:-}" ]; then touch "$DIR/started"; while [ ! -e "$DIR/release" ]; do sleep 0.05; done; fi
  [ "$name" = "\${BREAK:-}" ] && exit 0
  echo "--- PASS: $name (0.00s)"
done
echo PASS
`, {mode: 0o755});
  fs.writeFileSync(path.join(dir, 'go'), `#!/bin/sh
case "$*" in
  'test -c -o '*) cp "$DIR/binary" "$4" ;;
  'list ./...') printf 'x/internal/cmd\\nx/internal/git\\n' ;;
  *) echo "go $*" >> "$DIR/go.log"; exit "\${OTHERS:-0}" ;;
esac
`, {mode: 0o755});
  const env = {...process.env, PATH: `${dir}:${process.env.PATH}`, BBS_GO_TEST_LOCK: path.join(dir, 'lock'), DIR: dir, GO_TEST_SHARDS: '2'};
  return {dir, env, ran: () => fs.readFileSync(path.join(dir, 'ran'), 'utf8').trim().split('\n').sort()};
}

const run = (env, ...args) => spawnSync('bash', [script, ...args], {encoding: 'utf8', env});

test('the shards run every test once, and the other packages', (t) => {
  const f = fixture(t);
  const res = run(f.env);
  assert.equal(res.status, 0, res.stdout + res.stderr);
  assert.deepEqual(f.ran(), ['TestA', 'TestB', 'TestC', 'TestD', 'TestE']);
  assert.match(res.stdout, /5 of 5 tests finished in 2 processes\nok/);
  assert.equal(fs.readFileSync(path.join(f.dir, 'go.log'), 'utf8').trim(), 'go test -p 2 x/internal/git');
});

test('more shards than tests is not a failure', (t) => {
  const f = fixture(t);
  assert.equal(run({...f.env, GO_TEST_SHARDS: '8'}).status, 0);
  assert.equal(f.ran().length, 5);
});

test('a test that ends without a result fails the run, even with exit 0', (t) => {
  const f = fixture(t);
  const res = run({...f.env, BREAK: 'TestC'});
  assert.equal(res.status, 1);
  assert.match(res.stdout, /FAIL\n$/);
});

test('a failure in another package fails the run', (t) => {
  assert.equal(run({...fixture(t).env, OTHERS: '1'}).status, 1);
});

test('arguments go to go test as they are', (t) => {
  const f = fixture(t);
  assert.equal(run({...f.env, OTHERS: '3'}, './internal/cmd', '-run', 'TestA').status, 3);
  assert.equal(fs.readFileSync(path.join(f.dir, 'go.log'), 'utf8').trim(), 'go test ./internal/cmd -run TestA');
});

test('a second whole suite waits for the first', {timeout: 30_000}, async (t) => {
  const f = fixture(t);
  const first = spawn('bash', [script], {env: {...f.env, HOLD: 'TestA'}, stdio: 'ignore'});
  while (!fs.existsSync(path.join(f.dir, 'started'))) await new Promise((r) => setTimeout(r, 20));
  const second = spawn('bash', [script], {env: f.env, stdio: ['ignore', 'ignore', 'pipe']});
  const [notice] = await once(second.stderr, 'data');
  assert.match(String(notice), /another whole-suite run is going/);
  fs.writeFileSync(path.join(f.dir, 'release'), '');
  const codes = await Promise.all([once(first, 'exit'), once(second, 'exit')]);
  assert.deepEqual(codes.map(([code]) => code), [0, 0]);
  assert.equal(f.ran().length, 10);
});
