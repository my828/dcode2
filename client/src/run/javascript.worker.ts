/// <reference lib="webworker" />
// Runs JavaScript in a worker, away from the page. The worker has no access
// to the page or its storage, and the page can end it at any time.

import type { FromWorker, ToWorker } from "./messages";

function send(message: FromWorker) {
  postMessage(message);
}

// Formats a value roughly the way browser consoles and Node do.
function show(value: unknown, depth = 0): string {
  if (typeof value === "string") return depth === 0 ? value : JSON.stringify(value);
  if (typeof value === "function") return `[Function ${value.name || "(anonymous)"}]`;
  if (typeof value === "bigint") return `${value}n`;
  if (typeof value === "symbol" || value === undefined || value === null) return String(value);
  if (typeof value !== "object") return String(value);
  if (value instanceof Error) return value.stack ?? `${value.name}: ${value.message}`;
  if (depth > 3) return Array.isArray(value) ? "[Array]" : "[Object]";
  if (Array.isArray(value)) return `[ ${value.map((v) => show(v, depth + 1)).join(", ")} ]`;
  if (value instanceof Map) {
    const items = [...value].map(([k, v]) => `${show(k, depth + 1)} => ${show(v, depth + 1)}`);
    return `Map(${value.size}) { ${items.join(", ")} }`;
  }
  if (value instanceof Set) {
    return `Set(${value.size}) { ${[...value].map((v) => show(v, depth + 1)).join(", ")} }`;
  }
  const entries = Object.entries(value).map(([k, v]) => `${k}: ${show(v, depth + 1)}`);
  return entries.length ? `{ ${entries.join(", ")} }` : "{}";
}

const print = (type: "stdout" | "stderr") => (...args: unknown[]) =>
  send({ type, text: args.map((a) => show(a)).join(" ") + "\n" });

console.log = console.info = console.debug = print("stdout");
console.warn = console.error = print("stderr");

// Code runs inside an async function so top-level await works. The function
// wrapper adds lines before the user's code; measure how many so error line
// numbers can point at the user's own lines.
const AsyncFunction = Object.getPrototypeOf(async () => {}).constructor as new (
  body: string,
) => () => Promise<unknown>;

function errorLine(stack: string): number | null {
  const match = /<anonymous>:(\d+):\d+/.exec(stack);
  return match ? Number(match[1]) : null;
}

let wrapperLines = 0;
try {
  new AsyncFunction("throw new Error()")().catch((err: Error) => {
    wrapperLines = (errorLine(err.stack ?? "") ?? 1) - 1;
  });
} catch {
  // Leave the offset at 0.
}

function describeError(err: unknown): string {
  if (!(err instanceof Error)) return `Uncaught ${show(err)}`;
  const line = errorLine(err.stack ?? "");
  const where = line === null ? "" : ` (line ${line - wrapperLines})`;
  return `${err.name}: ${err.message}${where}`;
}

// Errors from callbacks that run after the main code, e.g. in a setTimeout.
addEventListener("error", (event) => {
  event.preventDefault();
  send({ type: "stderr", text: describeError(event.error ?? event.message) + "\n" });
});
addEventListener("unhandledrejection", (event) => {
  event.preventDefault();
  send({ type: "stderr", text: describeError(event.reason) + "\n" });
});

onmessage = async (event: MessageEvent<ToWorker>) => {
  if (event.data.type !== "run") return;
  let fn: () => Promise<unknown>;
  try {
    fn = new AsyncFunction(event.data.code);
  } catch (err) {
    // Syntax errors are caught here, before anything runs.
    send({ type: "stderr", text: describeError(err) + "\n" });
    send({ type: "done", ok: false });
    return;
  }
  send({ type: "started" });
  try {
    await fn();
    send({ type: "done", ok: true });
  } catch (err) {
    send({ type: "stderr", text: describeError(err) + "\n" });
    send({ type: "done", ok: false });
  }
};
