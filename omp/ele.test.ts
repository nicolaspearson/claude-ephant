// Tests for ele's omp extension, outside plugin/: as of 2026-12-08, omp 19.4.9 loads every file in hooks/pre/ as an
// extension, and every file under plugin/ is copied into each install.
import { afterAll, beforeEach, describe, expect, test } from "bun:test";
import * as fs from "node:fs";
import * as os from "node:os";
import * as path from "node:path";
import ele, { pluginRoot } from "../plugin/hooks/pre/ele.ts";

type Handler = (event: object, ctx: object) => Promise<unknown>;

const scratch = fs.mkdtempSync(path.join(os.tmpdir(), "ele-omp-"));
const bin = path.join(scratch, "bin");
const log = path.join(scratch, "calls.log");
const originalPath = process.env.PATH;
fs.mkdirSync(bin);
// Logs each call's arguments and stdin, then prints the reply its subcommand's variable holds.
fs.writeFileSync(
	path.join(bin, "ele"),
	`#!/bin/sh
input=$(cat)
printf '%s\\t%s\\n' "$*" "$input" >> "$ELE_FAKE_LOG"
case "$1 $2" in
session-start*) printf '%s' "$ELE_FAKE_START" ;;
"checkpoint gate") printf '%s' "$ELE_FAKE_GATE" ;;
stop-check*) printf '%s' "$ELE_FAKE_STOP" ;;
subagent-model*) printf '%s' "$ELE_FAKE_MODEL" ;;
esac
`,
	{ mode: 0o755 },
);

afterAll(() => {
	process.env.PATH = originalPath;
	fs.rmSync(scratch, { force: true, recursive: true });
});

type Command = { description: string; handler: (args: string, ctx: object) => Promise<unknown> };

type Model = { id: string; provider: string };

function load(
	options: {
		branch?: Array<{ type: string }>;
		commands?: "absent" | "throw";
		current?: Model | null;
		kind?: "main" | "sub";
		models?: Model[];
	} = {},
) {
	const handlers = new Map<string, Handler[]>();
	const commands = new Map<string, Command>();
	const sent: object[] = [];
	const notes: Array<[string, string]> = [];
	ele({
		on: (event: string, handler: Handler) => handlers.set(event, [...(handlers.get(event) ?? []), handler]),
		...(options.commands === "absent"
			? {}
			: {
					registerCommand: (name: string, command: Command) => {
						if (options.commands === "throw") throw new Error("refused");
						commands.set(name, command);
					},
				}),
		sendMessage: (message: object) => sent.push(message),
	} as unknown as Parameters<typeof ele>[0]);
	const ctx = {
		agent: { kind: options.kind ?? "main" },
		cwd: scratch,
		sessionManager: {
			getBranch: () => options.branch ?? [],
			getSessionFile: () => path.join(scratch, "session.jsonl"),
			getSessionId: () => "01a2558b-377c-72e5-86d4-d4037dbab236",
		},
		ui: { notify: (text: string, level: string) => notes.push([text, level]) },
		...(options.models ? { models: { current: () => (options.current === undefined ? options.models![0] : (options.current ?? undefined)), list: () => options.models! } } : {}),
	};
	// One after another, as omp runs an event's handlers.
	const fireAll = async (event: string, payload: object = {}) => {
		const results: unknown[] = [];
		for (const handler of handlers.get(event)!) results.push(await handler({ type: event, ...payload }, ctx));
		return results;
	};
	const fire = async (event: string, payload: object = {}) => {
		const results = await fireAll(event, payload);
		if (results.length !== 1) throw new Error(`${event} has ${results.length} handlers; use fireAll`);
		return results[0];
	};
	const typed = (text: string) => fire("input", { source: "interactive", text });
	return { commands, ctx, fire, fireAll, handlers, notes, sent, typed };
}

function calls(): string[] {
	return fs.existsSync(log) ? fs.readFileSync(log, "utf8").replace(/\n$/, "").split("\n") : [];
}

beforeEach(() => {
	process.env.PATH = `${bin}${path.delimiter}${originalPath}`;
	process.env.ELE_FAKE_LOG = log;
	for (const name of ["ELE_FAKE_START", "ELE_FAKE_GATE", "ELE_FAKE_STOP", "ELE_FAKE_MODEL"]) delete process.env[name];
	fs.rmSync(log, { force: true });
});

describe("ele's omp extension", () => {
	test("a new session gets ele's start block and the user its message", async () => {
		process.env.ELE_FAKE_START = JSON.stringify({
			hookSpecificOutput: { additionalContext: "Live notes from ele.", hookEventName: "SessionStart" },
			systemMessage: "No owner covers this directory; /ele:setup maps it. /ele:checkpoint-stats too.",
		});
		const { fire, notes, sent } = load();

		await fire("session_start");

		expect(sent).toEqual([
			{ content: "Live notes from ele.", customType: "ele-session-start", details: { source: "startup" }, display: false },
		]);
		expect(notes).toEqual([["No owner covers this directory; /ele:setup maps it. /ele:checkpoint-stats too.", "info"]]);
		expect(calls()[0]).toStartWith("session-start\t");
		expect(JSON.parse(calls()[0].split("\t")[1])).toEqual({ session_id: "01a2558b-377c-72e5-86d4-d4037dbab236", source: "startup" });
	});

	test("a resumed session only syncs", async () => {
		process.env.ELE_FAKE_START = "plain block";
		const { fire, sent } = load({ branch: [{ type: "session_init" }, { type: "message" }] });

		await fire("session_start");

		expect(sent).toEqual([]);
		expect(calls()).toEqual(["sync --background\t"]);
	});

	test("a stop runs the gate and stop-check as two handlers, each continuing with its own context", async () => {
		process.env.ELE_FAKE_GATE = JSON.stringify({ hookSpecificOutput: { additionalContext: "A", hookEventName: "Stop" } });
		process.env.ELE_FAKE_STOP = JSON.stringify({
			hookSpecificOutput: { additionalContext: "B", hookEventName: "Stop" },
			systemMessage: "Context 160k.",
		});
		const { fireAll, notes } = load();

		const results = await fireAll("session_stop", { session_file: "/s/file.jsonl", session_id: "sid", stop_hook_active: false });

		expect(results).toEqual([
			{ additionalContext: "A", continue: true },
			{ additionalContext: "B", continue: true },
		]);
		expect(notes).toEqual([["Context 160k.", "info"]]);
		const [gate, stop] = calls();
		expect(gate).toStartWith("checkpoint gate\t");
		expect(stop).toStartWith("stop-check\t");
		const input = { cwd: scratch, stop_hook_active: false, transcript_path: "/s/file.jsonl" };
		// The gate keys on the snapshot's id, which a context reset leaves while the event's changes.
		expect(JSON.parse(gate.split("\t")[1])).toEqual({ ...input, session_id: "01a2558b-377c-72e5-86d4-d4037dbab236" });
		expect(JSON.parse(stop.split("\t")[1])).toEqual({ ...input, session_id: "sid" });
	});

	test("a shutdown forgets the session's edited paths and syncs", async () => {
		const { fire } = load();

		await fire("session_shutdown");

		expect(calls().sort()).toEqual(['checkpoint end\t{"session_id":"01a2558b-377c-72e5-86d4-d4037dbab236"}', "sync --background\t"]);
	});

	test("a quiet stop lets the turn end", async () => {
		const { fireAll } = load();

		expect(await fireAll("session_stop", { session_file: "/s/file.jsonl", session_id: "sid" })).toStrictEqual([undefined, undefined]);
		expect(await fireAll("session_stop", { session_id: "sid" })).toStrictEqual([undefined, undefined]);
	});

	test("an ele agent spawns on its front matter's model and effort, or the user's model option", async () => {
		const { fire, notes } = load();

		expect(await fire("before_subagent_spawn", { agent: "explorer" })).toEqual({ model: ["sonnet:medium"] });
		expect(JSON.parse(calls()[0].split("\t")[1])).toEqual({ tool_input: { subagent_type: "ele:explorer" } });
		process.env.ELE_FAKE_MODEL = JSON.stringify({ hookSpecificOutput: { updatedInput: { model: "opus", subagent_type: "ele:explorer" } } });
		expect(await fire("before_subagent_spawn", { agent: "explorer", patterns: ["anthropic/claude-opus-5-5"] })).toEqual({
			model: ["opus:medium", "anthropic/claude-opus-5-5"],
		});
		delete process.env.ELE_FAKE_MODEL;
		expect(await fire("before_subagent_spawn", { agent: "review-reader" })).toBeUndefined();
		expect(await fire("before_subagent_spawn", { agent: "scout" })).toBeUndefined();
		expect(notes).toEqual([]);
	});

	test("an alias spawns the family's newest model on the session's provider", async () => {
		const { fire } = load({
			models: [
				{ id: "claude-opus-5-5", provider: "anthropic" },
				{ id: "claude-sonnet-4-5", provider: "anthropic" },
				{ id: "claude-sonnet-5-5", provider: "anthropic" },
				{ id: "claude-sonnet-5", provider: "anthropic" },
				{ id: "claude-sonnet-4-20250514", provider: "anthropic" },
				{ id: "claude-sonnet-6", provider: "other" },
				{ id: "claude-opus-4-8", provider: "anthropic" },
			],
		});

		expect(await fire("before_subagent_spawn", { agent: "explorer" })).toEqual({ model: ["anthropic/claude-sonnet-5-5:medium"] });
		expect(await fire("before_subagent_spawn", { agent: "architect" })).toEqual({ model: ["anthropic/claude-opus-5-5:high"] });
	});

	test("an inherit agent spawns on the session's model at its own effort", async () => {
		const { fire } = load({
			current: { id: "claude-opus-5-5", provider: "anthropic" },
			models: [
				{ id: "claude-sonnet-5-5", provider: "anthropic" },
				{ id: "claude-opus-5-5", provider: "anthropic" },
			],
		});

		expect(await fire("before_subagent_spawn", { agent: "session-reviewer", patterns: ["anthropic/claude-sonnet-5-5"] })).toEqual({
			model: ["anthropic/claude-opus-5-5:high", "anthropic/claude-sonnet-5-5"],
		});
		expect(await fire("before_subagent_spawn", { agent: "review-reader" })).toEqual({ model: ["anthropic/claude-opus-5-5:medium"] });
	});

	test("an inherit agent with no session model leaves the spawn to omp", async () => {
		const { fire, notes } = load({ current: null, models: [{ id: "claude-opus-5-5", provider: "anthropic" }] });

		expect(await fire("before_subagent_spawn", { agent: "session-reviewer" })).toBeUndefined();
		expect(notes).toEqual([]);
	});

	test("each prompt snapshots the working tree", async () => {
		const { fire } = load();

		await fire("before_agent_start", { reason: "revive" });
		expect(calls()).toEqual([]);
		await fire("before_agent_start", { reason: "prompt" });
		expect(JSON.parse(calls()[0].split("\t")[1])).toEqual({
			session_id: "01a2558b-377c-72e5-86d4-d4037dbab236",
			transcript_path: path.join(scratch, "session.jsonl"),
		});
	});

	test("a subagent session runs nothing", async () => {
		const { fire, sent } = load({ kind: "sub" });

		await fire("session_start");

		expect(sent).toEqual([]);
		expect(calls()).toEqual([]);
	});

	test("without ele on PATH every handler resolves and the user is warned once", async () => {
		process.env.PATH = path.join(scratch, "empty");
		const { fire, fireAll, notes } = load();

		await fire("session_start");
		await fire("session_clear");
		expect(await fireAll("session_stop", { session_file: "/s/file.jsonl", session_id: "sid" })).toStrictEqual([undefined, undefined]);
		expect(await fire("before_subagent_spawn", { agent: "explorer" })).toEqual({ model: ["sonnet:medium"] });
		await fire("session_shutdown");

		expect(notes).toEqual([["ele is not on PATH; ele's omp hooks do nothing until it is", "warning"]]);
	});

	test("each skill directory is an ele: command described by its front matter", () => {
		const { commands } = load();
		const directories = fs
			.readdirSync(path.join(pluginRoot, "skills"), { withFileTypes: true })
			.filter((entry) => entry.isDirectory())
			.map((entry) => `ele:${entry.name}`);

		expect([...commands.keys()].sort()).toEqual(directories.sort());
		const plan = fs.readFileSync(path.join(pluginRoot, "skills", "plan", "SKILL.md"), "utf8");
		expect(commands.get("ele:plan")!.description).toBe(/^description: (.+)$/m.exec(plan)![1]);
		for (const command of commands.values()) expect(command.description).not.toBe("");
	});

	test("a typed /ele:<skill> becomes /skill:<skill>, and nothing else is rewritten", async () => {
		const { typed } = load();

		expect(await typed("/ele:plan")).toEqual({ text: "/skill:plan" });
		expect(await typed("/ele:plan new omp-support")).toEqual({ text: "/skill:plan new omp-support" });
		expect(await typed("/ele:plan-audit candidates")).toEqual({ text: "/skill:plan-audit candidates" });
		expect(await typed("/ele:flag\nlist")).toEqual({ text: "/skill:flag\nlist" });
		for (const text of [
			" /ele:plan",
			"run /ele:plan",
			"/ele:planner",
			"/ele:plan:x",
			"/ele:checkpoint-stats",
			"/ele:explorer",
			"/skill:plan",
			"/plan",
		]) {
			expect(await typed(text)).toBeUndefined();
		}
	});

	test("a subagent's input is left alone", async () => {
		const { typed } = load({ kind: "sub" });

		expect(await typed("/ele:plan")).toBeUndefined();
	});

	test("a command run without the rewrite warns with the skill's omp name", async () => {
		const { commands, ctx, notes } = load();

		await commands.get("ele:plan")!.handler("new x", ctx);
		await commands.get("ele:setup")!.handler("", ctx);

		expect(notes).toEqual([
			["ele: /ele:plan did not reach the skill here; type /skill:plan new x", "warning"],
			["ele: /ele:setup did not reach the skill here; type /skill:setup", "warning"],
		]);
	});

	test("with no UI the command's warning goes to stderr", async () => {
		const { commands, ctx, notes } = load();
		const written: string[] = [];
		const write = process.stderr.write;
		process.stderr.write = ((chunk: string) => written.push(chunk)) as typeof process.stderr.write;
		try {
			await commands.get("ele:plan")!.handler("", { ...ctx, hasUI: false });
		} finally {
			process.stderr.write = write;
		}

		expect(written).toEqual(["ele: /ele:plan did not reach the skill here; type /skill:plan\n"]);
		expect(notes).toEqual([]);
	});

	for (const commands of ["absent", "throw"] as const) {
		test(`a host whose registerCommand is ${commands} keeps every handler`, async () => {
			const { handlers, typed } = load({ commands });

			expect([...handlers].flatMap(([event, list]) => list.map(() => event)).sort()).toEqual([
				"before_agent_start",
				"before_subagent_spawn",
				"input",
				"session_clear",
				"session_compact",
				"session_shutdown",
				"session_start",
				"session_stop",
				"session_stop",
				"session_switch",
			]);
			expect(await typed("/ele:plan")).toEqual({ text: "/skill:plan" });
		});
	}
});
