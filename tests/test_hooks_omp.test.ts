import { expect, test } from "bun:test";
import { copyFileSync, existsSync, mkdirSync, mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { spawnSync } from "node:child_process";
import type { ExtensionAPI, ExtensionContext, ExecResult } from "@oh-my-pi/pi-coding-agent";
import babysit from "../hooks/omp";

type Handler = (event: unknown, ctx: ExtensionContext) => unknown;
type ExecCall = [command: string, args: string[], options?: Record<string, unknown>];

function fakeCtx(cwd: string, sessionId: string): ExtensionContext {
  // Minimal fake — the extension only reads cwd + sessionManager.getSessionId.
  return { cwd, sessionManager: { getSessionId: () => sessionId } } as unknown as ExtensionContext;
}

function harness(result: ExecResult = { code: 0, killed: false, stdout: "", stderr: "" }) {
  const handlers = new Map<string, Handler>();
  const calls: ExecCall[] = [];
  const sent: unknown[][] = [];
  const pi = {
    on(name: string, handler: Handler) { handlers.set(name, handler); },
    async exec(command: string, args: string[], options?: Record<string, unknown>): Promise<ExecResult> {
      calls.push([command, args, options]);
      return result;
    },
    sendMessage(...args: unknown[]) { sent.push(args); },
  };
  babysit(pi as unknown as ExtensionAPI); // structural fake: only these are used
  return { handlers, calls, sent, ctx: fakeCtx("/tmp", "omp-test") };
}

// The extension runs the `bbs` next to its own folder first. Tests that care
// which binary that is import a copy, because the checkout's ./bbs can be the
// installed one (`bbs setup` links to it).
async function isolatedExtension(): Promise<{ dir: string; extension: typeof babysit }> {
  const dir = mkdtempSync(join(tmpdir(), "bbs-omp-ext-"));
  mkdirSync(join(dir, "hooks"));
  copyFileSync(join(import.meta.dir, "..", "hooks", "omp.ts"), join(dir, "hooks", "omp.ts"));
  return { dir, extension: (await import(join(dir, "hooks", "omp.ts"))).default };
}

test("OMP passes hook input as argv data and only gates the shell", async () => {
  const { handlers, calls, ctx } = harness();
  const command = 'echo "$(touch SHOULD_NOT_EXIST)"';
  expect(await handlers.get("tool_call")!({ toolName: "bash", input: { command } }, ctx)).toBeUndefined();
  // argv shape: bbs hooks <name> --payload <json> — the payload is an argv
  // value, never interpolated into a shell string.
  expect(calls[0][1]).toEqual(["hooks", "pre-tool-gate", "--payload", expect.any(String)]);
  expect(JSON.parse(calls[0][1][3]).tool_input.command).toBe(command);
  expect(calls[0][1].join(" ")).not.toContain(command);
});

test("OMP reports another tool's name once per 10 s, without its input or a wait", async () => {
  const handlers = new Map<string, Handler>();
  const calls: ExecCall[] = [];
  const pi = {
    on(name: string, handler: Handler) { handlers.set(name, handler); },
    // Never settles: a tool call that awaited the report would time the test out.
    exec(command: string, args: string[]): Promise<ExecResult> {
      calls.push([command, args]);
      return new Promise<ExecResult>(() => {});
    },
  };
  babysit(pi as unknown as ExtensionAPI);
  const ctx = fakeCtx("/tmp", "omp-test");
  const read = () => handlers.get("tool_call")!({ toolName: "read", input: { path: "/srv/secret" } }, ctx);
  expect(await read()).toBeUndefined();
  expect(calls).toHaveLength(1);
  expect(calls[0][1][1]).toBe("session-writer");
  expect(calls[0][1].join(" ")).not.toContain("secret");
  expect(JSON.parse(calls[0][1][3])).toEqual({
    agent: "omp", session_id: "omp-test", cwd: "/tmp", tool_input: {},
    tool_name: "read", hook_event_name: "PreToolUse",
  });
  await read();
  expect(calls).toHaveLength(1);
  await handlers.get("tool_call")!({ toolName: "edit", input: {} }, ctx);
  expect(calls).toHaveLength(2);
  const now = Date.now;
  Date.now = () => now() + 10_001;
  try { await read(); } finally { Date.now = now; }
  expect(calls).toHaveLength(3);
});

for (const permissionDecision of ["deny", "ask"]) {
  test(`OMP blocks ${permissionDecision} with the check's reason`, async () => {
    const { handlers, ctx } = harness({ code: 0, killed: false, stderr: "",
      stdout: JSON.stringify({ hookSpecificOutput: { permissionDecision, permissionDecisionReason: "Run review" } }) });
    expect(await handlers.get("tool_call")!({ toolName: "bash", input: {} }, ctx))
      .toEqual({ block: true, reason: "Run review" });
  });
}

test("OMP blocks process failure, timeout, and malformed responses", async () => {
  for (const result of [
    { code: 127, killed: false, stdout: "", stderr: "missing" },
    { code: 0, killed: true, stdout: "", stderr: "" },
    { code: 0, killed: false, stdout: "invalid", stderr: "" },
    { code: 0, killed: false, stdout: "{}", stderr: "" },
  ]) {
    const { handlers, ctx } = harness(result);
    expect((await handlers.get("tool_call")!({ toolName: "bash", input: {} }, ctx)) as { block: boolean }).toMatchObject({ block: true });
  }
});

test("OMP refreshes session identity at start and after shell tools", async () => {
  const { handlers, calls, ctx } = harness();
  await handlers.get("session_start")!({}, ctx);
  await handlers.get("tool_result")!({ toolName: "bash" }, ctx);
  expect(calls).toHaveLength(2);
  expect(JSON.parse(calls[0][1][3])).toMatchObject({ agent: "omp", session_id: "omp-test" });
  expect(calls[0][1][1]).toBe("session-writer");
  expect(JSON.parse(calls[1][1][3])).toMatchObject({ tool_name: "bash", hook_event_name: "PostToolUse" });
});

test("OMP adds the working rules at start and after a compaction, hidden and without a turn", async () => {
  const { handlers, calls, sent, ctx } = harness({ code: 0, killed: false, stderr: "",
    stdout: JSON.stringify({ hookSpecificOutput: { hookEventName: "SessionStart", additionalContext: "rules" } }) });
  const sub = { ...ctx, agent: { kind: "sub" } } as unknown as ExtensionContext;
  await handlers.get("session_start")!({}, ctx);
  await handlers.get("session_start")!({}, sub);
  await handlers.get("session_compact")!({}, ctx);
  await handlers.get("session_clear")!({}, ctx);
  expect(calls.map((c) => JSON.parse(c[1][3]).hook_event_name))
    .toEqual(["SessionStart", "SubagentStart", "SessionStart", "SessionStart"]);
  expect(sent).toHaveLength(4);
  expect(sent[0]).toEqual([
    { customType: "bbs-session-rules", content: "rules", display: false, attribution: "agent" },
    { deliverAs: "nextTurn" },
  ]);
});

test("OMP starts without the rules when the hook fails or an older bbs prints nothing", async () => {
  for (const result of [
    { code: 2, killed: false, stdout: "", stderr: "unknown hook" },
    { code: 0, killed: true, stdout: "", stderr: "" },
    { code: 0, killed: false, stdout: "", stderr: "" },
    { code: 0, killed: false, stdout: "invalid", stderr: "" },
  ]) {
    const { handlers, sent, ctx } = harness(result);
    expect(await handlers.get("session_start")!({}, ctx)).toBeUndefined();
    expect(sent).toHaveLength(0);
  }
});

test("OMP checks worker reports at session_stop and preserves native block decisions", async () => {
  const previous = process.env.ORCA_TERMINAL_HANDLE;
  process.env.ORCA_TERMINAL_HANDLE = "term-worker";
  try {
    const { handlers, calls, ctx } = harness({ code: 0, killed: false, stderr: "",
      stdout: JSON.stringify({ decision: "block", reason: "Report ctx-current through Orca" }) });
    // One reminder per stop: the continuation ends freely, the next stop asks again.
    const reminder = { decision: "block", reason: "Report ctx-current through Orca" };
    for (const want of [reminder, undefined, reminder]) {
      expect(await handlers.get("session_stop")!({}, ctx)).toEqual(want);
    }
    expect(calls[0][1][1]).toBe("worker-report-gate");
    const settled = harness();
    expect(await settled.handlers.get("session_stop")!({}, settled.ctx)).toBeUndefined();
  } finally {
    if (previous === undefined) delete process.env.ORCA_TERMINAL_HANDLE;
    else process.env.ORCA_TERMINAL_HANDLE = previous;
  }
});

test("OMP never blocks a stop on a failed or malformed report check", async () => {
  const previous = process.env.ORCA_TERMINAL_HANDLE;
  process.env.ORCA_TERMINAL_HANDLE = "term-worker";
  try {
    for (const result of [
      { code: 127, killed: false, stdout: "", stderr: "missing" },
      { code: 0, killed: true, stdout: "", stderr: "" },
      { code: 0, killed: false, stdout: "invalid", stderr: "" },
      { code: 0, killed: false, stdout: "{}", stderr: "" },
      { code: 0, killed: false, stdout: '{"decision":"block","reason":""}', stderr: "" },
    ]) {
      const { handlers, ctx } = harness(result);
      expect(await handlers.get("session_stop")!({}, ctx)).toBeUndefined();
    }
  } finally {
    if (previous === undefined) delete process.env.ORCA_TERMINAL_HANDLE;
    else process.env.ORCA_TERMINAL_HANDLE = previous;
  }
});

test("OMP skips the stop gate outside Orca", async () => {
  const previous = process.env.ORCA_TERMINAL_HANDLE;
  delete process.env.ORCA_TERMINAL_HANDLE;
  try {
    const { handlers, calls, ctx } = harness();
    expect(await handlers.get("session_stop")!({}, ctx)).toBeUndefined();
    expect(calls).toHaveLength(0);
  } finally {
    if (previous !== undefined) process.env.ORCA_TERMINAL_HANDLE = previous;
  }
});

test("OMP executes the compiled hooks without a model or release command", async () => {
  const { dir, extension } = await isolatedExtension();
  try {
    const build = spawnSync("go", ["build", "-o", join(dir, "bbs"), "./cmd/bbs"],
      { cwd: join(import.meta.dir, ".."), encoding: "utf8" });
    if (build.status !== 0) return; // no Go toolchain — skip the exec half
    const state = join(dir, "state");
    const handlers = new Map<string, Handler>();
    const sent: { content: string }[] = [];
    const pi = {
      on(name: string, handler: Handler) { handlers.set(name, handler); },
      sendMessage(message: { content: string }) { sent.push(message); },
      async exec(command: string, args: string[], options?: Record<string, unknown>): Promise<ExecResult> {
        const result = spawnSync(command, args, { ...options, encoding: "utf8",
          env: { ...process.env, BABYSIT_HOME: state } });
        return { code: result.status ?? 1, killed: !!result.signal, stdout: result.stdout, stderr: result.stderr };
      },
    };
    extension(pi as unknown as ExtensionAPI);
    const ctx = fakeCtx(dir, "real-omp");
    await handlers.get("session_start")!({}, ctx);
    expect(existsSync(join(state, "sessions/omp-real-omp.yaml"))).toBe(true);
    expect(sent.map((m) => m.content)).toEqual([expect.stringContaining("bbs check --run")]);
    expect(await handlers.get("tool_call")!({ toolName: "bash", input: { command: "echo harmless" } }, ctx))
      .toBeUndefined();
    const activity = join(state, "activity/omp-real-omp.json");
    expect((await Bun.file(activity).json()).kind).toBe("run");
    await handlers.get("tool_call")!({ toolName: "read", input: {} }, ctx);
    await Bun.sleep(100); // the report is not awaited by the extension
    expect((await Bun.file(activity).json()).kind).toBe("read");
  } finally {
    rmSync(dir, { recursive: true });
  }
}, 300_000);

test("OMP falls back to PATH when the sibling bbs disappears mid-session", async () => {
  // Plugin cache dirs are versioned (`…___<version>`): `bbs install` deletes
  // the old sibling binary while a live session keeps running. The sibling
  // lookup must re-evaluate per call instead of replaying a stale path.
  const { dir, extension } = await isolatedExtension();
  try {
    const sibling = join(dir, "bbs");
    await Bun.write(sibling, ""); // placeholder sibling
    const handlers = new Map<string, Handler>();
    const commands: string[] = [];
    extension({
      on(name: string, handler: Handler) { handlers.set(name, handler); },
      async exec(command: string): Promise<ExecResult> {
        commands.push(command);
        return { code: 0, killed: false, stdout: "", stderr: "" };
      },
    } as unknown as ExtensionAPI);
    const ctx = fakeCtx("/tmp", "omp-test");
    await handlers.get("tool_call")!({ toolName: "bash", input: {} }, ctx);
    // The extension resolves symlinks (macOS /var), so compare by suffix.
    expect(commands[0].endsWith(join(dir, "bbs"))).toBe(true);
    rmSync(sibling);
    await handlers.get("tool_call")!({ toolName: "bash", input: {} }, ctx);
    expect(commands[1]).toBe("bbs");
  } finally {
    rmSync(dir, { recursive: true });
  }
});
