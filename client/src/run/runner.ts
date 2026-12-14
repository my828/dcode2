// Starts and stops code runs in Web Workers, one worker per language.
//
// The Python worker is kept between runs so Pyodide loads only once. The
// JavaScript worker is replaced on every run, so timers left over from the
// last run can't print into the next one. Stopping a run, by hand or at the
// time limit, ends its worker; the next run starts a fresh one.

import type { FromWorker, ToWorker } from "./messages";

export type RunLanguage = "python" | "javascript";

export const TIME_LIMIT_MS = 10_000;

export type RunEvents = {
  onLoading(): void;
  onStarted(): void;
  onOutput(text: string, stream: "stdout" | "stderr"): void;
  // How the run ended. "timeout" and "stopped" mean the code was cut off.
  onDone(result: "ok" | "error" | "timeout" | "stopped"): void;
};

function newWorker(language: RunLanguage): Worker {
  return language === "python"
    ? new Worker(new URL("./python.worker.ts", import.meta.url), { type: "module" })
    : new Worker(new URL("./javascript.worker.ts", import.meta.url), { type: "module" });
}

const workers: Partial<Record<RunLanguage, Worker>> = {};

function endWorker(language: RunLanguage) {
  workers[language]?.terminate();
  delete workers[language];
}

// Runs code and returns a function that stops it.
export function run(language: RunLanguage, code: string, events: RunEvents): () => void {
  if (language === "javascript") endWorker(language);
  const worker = (workers[language] ??= newWorker(language));

  let finished = false;
  let timer: number | undefined;

  function finish(result: "ok" | "error" | "timeout" | "stopped") {
    if (finished) return;
    finished = true;
    window.clearTimeout(timer);
    if (result === "timeout" || result === "stopped") endWorker(language);
    events.onDone(result);
  }

  worker.onmessage = (event: MessageEvent<FromWorker>) => {
    const message = event.data;
    switch (message.type) {
      case "loading":
        events.onLoading();
        break;
      case "started":
        // The time limit counts from when the code starts, not while Pyodide loads.
        events.onStarted();
        timer = window.setTimeout(() => finish("timeout"), TIME_LIMIT_MS);
        break;
      case "stdout":
      case "stderr":
        // JavaScript timers can still print after the main code is done.
        events.onOutput(message.text, message.type);
        break;
      case "done":
        finish(message.ok ? "ok" : "error");
        break;
    }
  };
  worker.onerror = (event) => {
    event.preventDefault();
    events.onOutput(`${event.message || "The runner crashed."}\n`, "stderr");
    endWorker(language);
    finish("error");
  };

  const message: ToWorker = { type: "run", code };
  worker.postMessage(message);
  return () => finish("stopped");
}
