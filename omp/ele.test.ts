// Tests for ele's omp extension, outside plugin/: as of 2026-12-08, omp 19.4.9 loads every file in hooks/pre/ as an
// extension, and every file under plugin/ is copied into each install.
import { afterAll, beforeEach, describe, expect, test } from "bun:test";
import * as fs from "node:fs";
import * as os from "node:os";
import * as path from "node:path";
import ele from "../plugin/hooks/pre/ele.ts";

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

type Model = { id: string; provider: string };

function load(options: { branch?: Array<{ type: string }>; kind?: "main" | "sub"; models?: Model[] } = {}) {
	const handlers = new Map<string, Handler>();
	const sent: object[] = [];
	const notes: Array<[string, string]> = [];
	ele({
		on: (event: string, handler: Handler) => handlers.set(event, handler),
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
		...(options.models ? { models: { current: () => options.models![0], list: () => options.models! } } : {}),
	};
	const fire = (event: string, payload: object = {}) => handlers.get(event)!({ type: event, ...payload }, ctx);
	return { fire, notes, sent };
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
		expect(notes).toEqual([["No owner covers this directory; /skill:setup maps it. /ele:checkpoint-stats too.", "info"]]);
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

	test("a stop continues with both hooks' context and shows their message", async () => {
		process.env.ELE_FAKE_GATE = JSON.stringify({ hookSpecificOutput: { additionalContext: "A", hookEventName: "Stop" } });
		process.env.ELE_FAKE_STOP = JSON.stringify({
			hookSpecificOutput: { additionalContext: "B", hookEventName: "Stop" },
			systemMessage: "Context 160k.",
		});
		const { fire, notes } = load();

		const result = await fire("session_stop", { session_file: "/s/file.jsonl", session_id: "sid", stop_hook_active: false });

		expect(result).toEqual({ additionalContext: "A\n\nB", continue: true });
		expect(notes).toEqual([["Context 160k.", "info"]]);
		const [gate, stop] = calls();
		expect(gate).toStartWith("checkpoint gate\t");
		expect(stop).toStartWith("stop-check\t");
		expect(JSON.parse(gate.split("\t")[1])).toEqual({
			cwd: scratch,
			session_id: "sid",
			stop_hook_active: false,
			transcript_path: "/s/file.jsonl",
		});
	});

	test("a quiet stop lets the turn end", async () => {
		const { fire } = load();

		expect(await fire("session_stop", { session_file: "/s/file.jsonl", session_id: "sid" })).toBeUndefined();
		expect(await fire("session_stop", { session_id: "sid" })).toBeUndefined();
	});

	test("an ele agent spawns on its front matter's model and effort, or the user's model option", async () => {
		const { fire } = load();

		expect(await fire("before_subagent_spawn", { agent: "explorer" })).toEqual({ model: ["sonnet:medium"] });
		expect(JSON.parse(calls()[0].split("\t")[1])).toEqual({ tool_input: { subagent_type: "ele:explorer" } });
		process.env.ELE_FAKE_MODEL = JSON.stringify({ hookSpecificOutput: { updatedInput: { model: "opus", subagent_type: "ele:explorer" } } });
		expect(await fire("before_subagent_spawn", { agent: "explorer", patterns: ["anthropic/claude-opus-5-5"] })).toEqual({
			model: ["opus:medium", "anthropic/claude-opus-5-5"],
		});
		delete process.env.ELE_FAKE_MODEL;
		expect(await fire("before_subagent_spawn", { agent: "review-reader" })).toBeUndefined();
		expect(await fire("before_subagent_spawn", { agent: "scout" })).toBeUndefined();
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
		const { fire, notes } = load();

		await fire("session_start");
		await fire("session_clear");
		expect(await fire("session_stop", { session_file: "/s/file.jsonl", session_id: "sid" })).toBeUndefined();
		expect(await fire("before_subagent_spawn", { agent: "explorer" })).toEqual({ model: ["sonnet:medium"] });
		await fire("session_shutdown");

		expect(notes).toEqual([["ele is not on PATH; ele's omp hooks do nothing until it is", "warning"]]);
	});
});
