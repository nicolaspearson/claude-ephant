// ele's hooks for omp. As of 2026-12-08, omp 19.4.9 loads every file here as an extension and never reads hooks.json,
// so this file runs the commands hooks.json runs for Claude Code, each with Claude Code-shaped hook JSON on stdin.
// Claude Code reads only hooks.json.
import * as fs from "node:fs";
import * as path from "node:path";
import type { ExtensionAPI } from "@oh-my-pi/pi-coding-agent";

type Context = {
	agent: { kind: "main" | "sub" };
	cwd: string;
	hasUI?: boolean;
	sessionManager: {
		getBranch(): Array<{ type: string }>;
		getSessionFile(): string | undefined;
		getSessionId(): string;
	};
	ui: { notify(text: string, level: "info" | "warning" | "error"): void };
	// Absent from hosts older than the facade: an alias then goes to omp as it is, and an inherit agent to omp's choice.
	models?: { current(): Model | undefined; list(): Model[] };
};

type Model = { id: string; provider: string };

type Result = { code: number; stderr: string; stdout: string };

type StopEvent = { session_file?: string; session_id: string; stop_hook_active?: boolean };

export const pluginRoot = path.resolve(import.meta.dir, "../..");

// As of 2026-12-08, omp 19.4.9 drops model and effort from a Claude Code plugin's agents, so spawns get them back from
// the front matter.
export const agentFront = readAgentFront(path.join(pluginRoot, "agents"));

const skills = new Map(
	fs
		.readdirSync(path.join(pluginRoot, "skills"), { withFileTypes: true })
		.filter((entry) => entry.isDirectory())
		.map((entry) => [entry.name, frontMatter(path.join(pluginRoot, "skills", entry.name, "SKILL.md"))("description") ?? ""]),
);

let warnedMissing = false;

function frontMatter(file: string): (key: string) => string | undefined {
	let block = "";
	try {
		block = /^---\n([\s\S]*?)\n---/.exec(fs.readFileSync(file, "utf8"))?.[1] ?? "";
	} catch {}
	return (key) => new RegExp(`^${key}:\\s*(.+?)\\s*$`, "m").exec(block)?.[1];
}

// Claude Code reads `sonnet`, `opus` and `haiku` as that family's newest model; omp matches an alias against every
// model it knows, an old one included, which an account may no longer serve. So an alias becomes the family's newest
// model the session can use, on the session's own provider where it has one; anything else goes to omp as written.
export function newestModel(alias: string, models: Model[], current: Model | undefined): string {
	if (!["haiku", "opus", "sonnet"].includes(alias)) return alias;
	const prefix = `claude-${alias}-`;
	// claude-sonnet-5-5 is [5, 5]; claude-sonnet-4-20250514 is [4]: a date ends the version.
	const version = (id: string) => {
		const parts: number[] = [];
		for (const part of id.slice(prefix.length).split("-")) {
			if (!/^\d{1,2}$/.test(part)) break;
			parts.push(Number(part));
		}
		return parts;
	};
	const family = models.filter((model) => model.id.startsWith(prefix));
	const own = family.filter((model) => model.provider === current?.provider);
	let best: Model | undefined;
	for (const model of own.length > 0 ? own : family) {
		const [a, b] = [version(model.id), best ? version(best.id) : []];
		const at = a.findIndex((part, index) => part !== (b[index] ?? -1));
		if (!best || (at >= 0 && a[at] > (b[at] ?? -1))) best = model;
	}
	return best ? `${best.provider}/${best.id}` : alias;
}

// ele's hook output: JSON with additionalContext for the model and systemMessage for the user, or plain text, which,
// as Claude Code treats a SessionStart hook's stdout, is context.
export function parseOutput(stdout: string): { context: string; message: string } {
	const text = stdout.trim();
	if (text === "") return { context: "", message: "" };
	try {
		const parsed = JSON.parse(text);
		if (parsed && typeof parsed === "object" && !Array.isArray(parsed)) {
			return {
				context: String(parsed.hookSpecificOutput?.additionalContext ?? ""),
				message: String(parsed.systemMessage ?? ""),
			};
		}
	} catch {}
	return { context: text, message: "" };
}

function readAgentFront(directory: string): Map<string, { effort?: string; model?: string }> {
	const front = new Map<string, { effort?: string; model?: string }>();
	for (const name of fs.readdirSync(directory)) {
		if (!name.endsWith(".md")) continue;
		const field = frontMatter(path.join(directory, name));
		front.set(name.slice(0, -".md".length), { effort: field("effort"), model: field("model") });
	}
	return front;
}

async function run(args: string[], input: object | undefined, ctx: Context, timeoutMs: number): Promise<Result | null> {
	let subprocess: Bun.Subprocess<"pipe" | "ignore", "pipe", "pipe">;
	try {
		subprocess = Bun.spawn({
			cmd: ["ele", ...args],
			cwd: ctx.cwd,
			env: {
				...process.env,
				ELE_HARNESS: "omp",
				PI_SESSION_FILE: ctx.sessionManager.getSessionFile() ?? "",
				PI_SESSION_ID: ctx.sessionManager.getSessionId(),
			},
			stderr: "pipe",
			stdin: input ? new Blob([JSON.stringify(input)]) : "ignore",
			stdout: "pipe",
		});
	} catch {
		if (!warnedMissing) {
			warnedMissing = true;
			ctx.ui.notify("ele is not on PATH; ele's omp hooks do nothing until it is", "warning");
		}
		return null;
	}
	const timer = setTimeout(() => subprocess.kill(), timeoutMs);
	try {
		const [stdout, stderr, code] = await Promise.all([
			new Response(subprocess.stdout).text(),
			new Response(subprocess.stderr).text(),
			subprocess.exited,
		]);
		const firstError = stderr.trim().split("\n")[0];
		if (code !== 0 && firstError) ctx.ui.notify(firstError, "warning");
		return { code, stderr, stdout };
	} finally {
		clearTimeout(timer);
	}
}

// As of 2026-12-09, omp 19.4.9 runs a skill only as /skill:<name>. Skills only: ele's plugin commands, /ele:checkpoint-stats
// among them, omp runs itself.
function skillInput(text: string): string | undefined {
	const match = /^\/ele:([a-z0-9-]+)(?=\s|$)/.exec(text);
	if (!match || !skills.has(match[1])) return undefined;
	return `/skill:${text.slice("/ele:".length)}`;
}

export default function ele(pi: ExtensionAPI) {
	// As of 2026-12-08, an uncaught throw ends the omp 19.4.9 session, so every handler keeps its own.
	const guarded =
		<E,>(handler: (event: E, ctx: Context) => Promise<unknown>) =>
		async (event: E, ctx: Context) => {
			if (ctx.agent?.kind !== "main") return undefined;
			try {
				return await handler(event, ctx);
			} catch (error) {
				ctx.ui.notify(`ele: ${error instanceof Error ? error.message : String(error)}`, "warning");
				return undefined;
			}
		};

	const sync = (ctx: Context, timeoutMs: number) => run(["sync", "--background"], undefined, ctx, timeoutMs);

	const start = async (source: string, ctx: Context) => {
		const result = await run(["session-start"], { session_id: ctx.sessionManager.getSessionId(), source }, ctx, 30_000);
		if (!result) return;
		const { context, message } = parseOutput(result.stdout);
		if (context) pi.sendMessage({ content: context, customType: "ele-session-start", details: { source }, display: false });
		if (message) ctx.ui.notify(message, "info");
	};

	// One loose signature for every event: this file reads only the fields it names, and its Context is the slice of
	// omp's it uses.
	const on = pi.on.bind(pi) as unknown as (event: string, handler: (event: never, ctx: Context) => Promise<unknown>) => void;

	on(
		"session_start",
		guarded(async (_event, ctx) => {
			// Resumed or continued: Claude Code shows no block on resume either.
			if (ctx.sessionManager.getBranch().some((entry) => entry.type === "message")) {
				await sync(ctx, 10_000);
				return;
			}
			await start("startup", ctx);
		}),
	);
	on(
		"session_switch",
		guarded(async (event: { reason?: string }, ctx) => {
			await sync(ctx, 10_000);
			if (event.reason === "new") await start("startup", ctx);
		}),
	);
	on("session_clear", guarded((_event, ctx) => start("clear", ctx)));
	on("session_compact", guarded((_event, ctx) => start("compact", ctx)));
	on(
		"before_agent_start",
		guarded(async (event: { reason?: string }, ctx) => {
			if (event.reason !== "prompt") return undefined;
			await run(
				["checkpoint", "snapshot"],
				{ session_id: ctx.sessionManager.getSessionId(), transcript_path: ctx.sessionManager.getSessionFile() ?? "" },
				ctx,
				5_000,
			);
			return undefined;
		}),
	);
	// One handler per command: as of 2026-12-16 (omp 19.6.1) omp gives each handler 30 s and drops a timed-out
	// handler's whole result, so a slow stop-check must not share the gate's handler. omp runs an event's handlers in
	// registration order and joins their context.
	const stop = (args: string[], timeoutMs: number, sessionId: (event: StopEvent, ctx: Context) => string) =>
		guarded(async (event: StopEvent, ctx) => {
			if (!event.session_file) return undefined;
			const input = {
				cwd: ctx.cwd,
				session_id: sessionId(event, ctx),
				stop_hook_active: event.stop_hook_active ?? false,
				transcript_path: event.session_file,
			};
			const result = await run(args, input, ctx, timeoutMs);
			if (!result) return undefined;
			const { context, message } = parseOutput(result.stdout);
			if (message) ctx.ui.notify(message, "info");
			// Advisory, not a block: ele never forces a stop, and neither command adds context once stop_hook_active is set.
			return context ? { additionalContext: context, continue: true } : undefined;
		});
	// The snapshot's id, and the one omp's Bash tool sets as PI_SESSION_ID, so an optout or run made there is the gate's;
	// as of 2026-12-18 (omp 19.6.1) the event's own is a fresh UUID after /clear.
	on("session_stop", stop(["checkpoint", "gate"], 10_000, (_event, ctx) => ctx.sessionManager.getSessionId()));
	// Ended under omp's 30 s, so a slow stop-check's handler returns nothing rather than omp timing it out.
	on("session_stop", stop(["stop-check"], 28_000, (event) => event.session_id));
	on(
		"session_shutdown",
		guarded(async (_event, ctx) => {
			// Together: as of 2026-12-08 (omp 19.4.9) omp gives this handler 2 s.
			await Promise.all([
				run(["checkpoint", "end"], { session_id: ctx.sessionManager.getSessionId() }, ctx, 1_500),
				sync(ctx, 1_500),
			]);
		}),
	);
	on(
		"before_subagent_spawn",
		guarded(async (event: { agent: string; patterns?: string[] }, ctx) => {
			const front = agentFront.get(event.agent);
			if (!front) return undefined;
			const result = await run(["subagent-model"], { tool_input: { subagent_type: `ele:${event.agent}` } }, ctx, 5_000);
			let alias: string | undefined;
			try {
				alias = JSON.parse(result?.stdout || "{}")?.hookSpecificOutput?.updatedInput?.model;
			} catch {}
			const chosen = alias || (front.model && front.model !== "inherit" ? front.model : undefined);
			const current = ctx.models?.current();
			// ele sets effort only as a `:<level>` suffix on a model, which omp 19.6.1 honoured as of 2026-12-16 (checkpoint
			// reviewer at high where a spawn with no suffix ran at medium), so an inherit agent with an effort gets the session's model to carry it.
			const session = front.effort && current ? `${current.provider}/${current.id}` : undefined;
			const model = chosen ? newestModel(chosen, ctx.models?.list() ?? [], current) : session;
			if (!model) return undefined;
			// omp's own patterns stay behind it as the retry chain, so a model the account refuses still spawns the agent.
			return { model: [front.effort ? `${model}:${front.effort}` : model, ...(event.patterns ?? [])] };
		}),
	);

	// After the handlers above, and each on its own, so a host lacking or refusing either leaves the rest in place.
	try {
		on(
			"input",
			guarded(async (event: { text: string }) => {
				const text = skillInput(event.text);
				return text === undefined ? undefined : { text };
			}),
		);
	} catch {}
	// The rows /ele lists. The input rewrite runs the skill first; a command runs only where omp fires no input. As of
	// 2026-12-09, omp 19.4.9's print mode is one, and drops ui.notify.
	const register = (pi as { registerCommand?: (name: string, command: object) => void }).registerCommand;
	for (const [name, description] of skills) {
		try {
			register?.call(pi, `ele:${name}`, {
				description,
				handler: async (args: string, ctx: Context) => {
					const warning = `ele: /ele:${name} did not reach the skill here; type /skill:${name}${args ? ` ${args}` : ""}`;
					if (ctx.hasUI === false) process.stderr.write(`${warning}\n`);
					else ctx.ui.notify(warning, "warning");
				},
			});
		} catch {}
	}
}
