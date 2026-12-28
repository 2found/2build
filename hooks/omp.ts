// OMP uses extension events, not Claude-style command-hook manifests.
import { existsSync, realpathSync } from "node:fs";
import { dirname, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import type { ExtensionAPI, ExtensionContext } from "@oh-my-pi/pi-coding-agent";

// The hooks are compiled into the bbs binary (`bbs hooks <name>`), so no bash
// or jq is required on any OS. A sibling build in this checkout wins over PATH
// so an in-repo extension exercises the same code the tests do; otherwise the
// installed `bbs` on PATH serves it (`bbs setup` / brew both put it there).
const repoRoot = resolve(dirname(realpathSync(fileURLToPath(import.meta.url))), "..");

export default function babysit(pi: ExtensionAPI) {
  async function run(name: string, ctx: ExtensionContext, input = {}, event = {}) {
    const payload = JSON.stringify({
      agent: "omp", session_id: ctx.sessionManager.getSessionId(),
      cwd: ctx.cwd, tool_input: input, ...event,
    });
    // pi.exec has no stdin channel — the payload travels as an argv value,
    // never interpolated into shell code. The sibling path is re-checked on
    // every call because the plugin cache dir is versioned (`…___<version>`):
    // an upgrade deletes the old sibling out from under a live session, and a
    // path captured once at module load would go stale.
    const bbs = ["bbs", "bbs.exe"].map((n) => resolve(repoRoot, n)).find(existsSync) ?? "bbs";
    return pi.exec(bbs, ["hooks", name, "--payload", payload], { cwd: ctx.cwd, timeout: 10000 });
  }

  async function heartbeat(ctx: ExtensionContext, event = {}) {
    // Session tracking is advisory; failure must not prevent tool execution.
    try { return await run("session-writer", ctx, {}, event); } catch { /* best effort */ }
  }

  // The working rules join the context as a hidden message that starts no turn,
  // and again once a compaction or /clear removed them. OMP binds the extension
  // to every subagent session too.
  async function addRules(ctx: ExtensionContext) {
    const hook_event_name = ctx.agent?.kind === "sub" ? "SubagentStart" : "SessionStart";
    const result = await heartbeat(ctx, { hook_event_name });
    try {
      if (!result || result.killed || result.code !== 0 || !result.stdout.trim()) return;
      const content = JSON.parse(result.stdout).hookSpecificOutput?.additionalContext;
      if (typeof content !== "string" || !content) return;
      pi.sendMessage({ customType: "bbs-session-rules", content, display: false, attribution: "agent" }, { deliverAs: "nextTurn" });
    } catch { /* a session without the rules still works */ }
  }

  // Activity for the factory floor: the tool's name, never its input, at most
  // once per 10 s for a tool. Callers never await it, so no tool waits on it.
  const reported = new Map<string, number>();
  function report(toolName: string, ctx: ExtensionContext) {
    const now = Date.now();
    if (now - (reported.get(toolName) ?? -Infinity) < 10_000) return;
    reported.set(toolName, now);
    void heartbeat(ctx, { tool_name: toolName, hook_event_name: "PreToolUse" });
  }

  pi.on("tool_call", async (event, ctx) => {
    // The bash kind is recorded by the release gate itself.
    if (event.toolName !== "bash") return report(event.toolName, ctx);
    try {
      const result = await run("pre-tool-gate", ctx, event.input);
      if (result.killed || result.code !== 0) {
        return { block: true, reason: `Babysit release gate failed: ${result.stderr || "timeout or process failure"}` };
      }
      if (!result.stdout.trim()) return;
      const decision = JSON.parse(result.stdout).hookSpecificOutput;
      if (decision?.permissionDecision === "deny" || decision?.permissionDecision === "ask") {
        return { block: true, reason: decision.permissionDecisionReason };
      }
      return { block: true, reason: "Babysit release gate returned an unexpected response." };
    } catch (error) {
      return { block: true, reason: `Babysit release gate failed: ${error}` };
    }
  });

  pi.on("session_start", async (_event, ctx) => addRules(ctx));
  pi.on("session_compact", async (_event, ctx) => addRules(ctx));
  pi.on("session_clear", async (_event, ctx) => addRules(ctx));
  pi.on("tool_result", async (event, ctx) => {
    if (event.toolName === "bash") await heartbeat(ctx, { tool_name: "bash", hook_event_name: "PostToolUse" });
  });

  // One reminder per stop: the stop after a block ends freely, and a failing
  // check never blocks, so a worker that cannot report never loops.
  let reminded = false;
  pi.on("session_stop", async (_event, ctx) => {
    if (!process.env.ORCA_TERMINAL_HANDLE) return;
    if (reminded) { reminded = false; return; }
    try {
      const result = await run("worker-report-gate", ctx);
      if (result.killed || result.code !== 0 || !result.stdout.trim()) return;
      const decision = JSON.parse(result.stdout);
      if (decision.decision === "block" && typeof decision.reason === "string" && decision.reason.trim()) {
        reminded = true;
        return { decision: "block", reason: decision.reason };
      }
    } catch { /* never block on a failed check */ }
  });
}
