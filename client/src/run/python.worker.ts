/// <reference lib="webworker" />
// Runs Python with Pyodide, the CPython interpreter compiled to WebAssembly.
// Pyodide is loaded once per worker from the jsDelivr CDN (about 10 MB, then
// cached by the browser).

import type { FromWorker, ToWorker } from "./messages";

const PYODIDE_URL = "https://cdn.jsdelivr.net/pyodide/v314.0.8/full/";

type Pyodide = {
  setStdout(options: { batched: (text: string) => void }): void;
  setStderr(options: { batched: (text: string) => void }): void;
  setStdin(options: { error: boolean }): void;
  runPythonAsync(code: string, options?: { globals?: unknown }): Promise<unknown>;
  globals: { get(name: string): (...args: unknown[]) => { destroy(): void } };
};

function send(message: FromWorker) {
  postMessage(message);
}

let pyodide: Promise<Pyodide> | null = null;

function loadPython(): Promise<Pyodide> {
  if (!pyodide) {
    send({ type: "loading" });
    pyodide = import(/* @vite-ignore */ `${PYODIDE_URL}pyodide.mjs`).then(
      async ({ loadPyodide }) => {
        const py: Pyodide = await loadPyodide({ indexURL: PYODIDE_URL });
        py.setStdout({ batched: (text) => send({ type: "stdout", text: text + "\n" }) });
        py.setStderr({ batched: (text) => send({ type: "stderr", text: text + "\n" }) });
        // There's no way to type input yet, so input() raises EOFError.
        py.setStdin({ error: true });
        return py;
      },
    );
  }
  return pyodide;
}

// Pyodide's tracebacks start with its own internal frames; keep only the
// part about the user's code, which Python names "<exec>".
function cleanTraceback(message: string): string {
  const lines = message.split("\n");
  const first = lines.findIndex((line) => line.includes('File "<exec>"'));
  if (first === -1) return message;
  const userLines = lines.slice(first).map((line) => line.replace('File "<exec>", ', ""));
  return ["Traceback (most recent call last):", ...userLines].join("\n");
}

onmessage = async (event: MessageEvent<ToWorker>) => {
  if (event.data.type !== "run") return;

  let py: Pyodide;
  try {
    py = await loadPython();
  } catch (err) {
    pyodide = null;
    send({ type: "stderr", text: `Couldn't load Python: ${String(err)}\n` });
    send({ type: "done", ok: false });
    return;
  }

  send({ type: "started" });
  // Each run gets fresh globals, so variables don't leak between runs.
  const globals = py.globals.get("dict")();
  try {
    await py.runPythonAsync(event.data.code, { globals });
    send({ type: "done", ok: true });
  } catch (err) {
    const message = err instanceof Error ? err.message : String(err);
    send({ type: "stderr", text: cleanTraceback(message).trimEnd() + "\n" });
    send({ type: "done", ok: false });
  } finally {
    globals.destroy();
  }
};
