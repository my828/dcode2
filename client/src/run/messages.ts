// Messages between the page and the code-running workers.

export type ToWorker = { type: "run"; code: string };

export type FromWorker =
  | { type: "loading" } // the language runtime is downloading
  | { type: "started" } // the code itself has started running
  | { type: "stdout"; text: string }
  | { type: "stderr"; text: string }
  | { type: "done"; ok: boolean };
