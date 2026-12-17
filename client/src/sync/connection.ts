// The WebSocket connection to a session on the server (server/room). It
// reconnects on its own, and keeps a copy of what the server has sent since
// the last "init" so editors that mount late can catch up.

export type Update = { clientID: string; changes: unknown };
export type DocState = { text: string; version: number };
export type BoardElement = { id: string; version: number; versionNonce: number };

export type InitMessage = {
  type: "init";
  docs: Record<string, DocState>;
  board: BoardElement[];
  language: string;
  timer: unknown;
  peers: number;
};

export type ServerMessage =
  | InitMessage
  | { type: "updates"; doc: string; updates: Update[] }
  | { type: "pushed"; doc: string; ok: boolean }
  | { type: "board"; elements: BoardElement[] }
  | { type: "set"; key: string; value: unknown }
  | { type: "peers"; count: number };

export type ClientMessage =
  | { type: "push"; doc: string; version: number; updates: Update[] }
  | { type: "board"; elements: BoardElement[] }
  | { type: "set"; key: "language" | "timer"; value: unknown };

export type Status = "connecting" | "open" | "reconnecting";

type Listener = (msg: ServerMessage) => void;

const MAX_RETRY_MS = 10_000;

// newer reports whether a should replace b, by Excalidraw's rule (and the
// server's): a higher version wins, and on a tie the lower versionNonce.
export function newer(a: BoardElement, b: BoardElement): boolean {
  return a.version > b.version || (a.version === b.version && a.versionNonce < b.versionNonce);
}

export class SessionConnection {
  // Increases with each "init". Editors made for an older generation are
  // out of date and get replaced.
  generation = 0;
  init: InitMessage | null = null;
  // Code updates received since the last init, per language.
  history: Record<string, Update[]> = {};
  // The latest copy of every whiteboard element.
  board = new Map<string, BoardElement>();

  private ws: WebSocket | null = null;
  private listeners = new Set<Listener>();
  private retries = 0;
  private retryTimer: number | undefined;
  private stopped = false;

  constructor(
    private sessionId: string,
    private onStatus: (status: Status) => void,
  ) {}

  start() {
    this.stopped = false;
    this.onStatus("connecting");
    this.open();
  }

  stop() {
    this.stopped = true;
    window.clearTimeout(this.retryTimer);
    this.ws?.close();
    this.ws = null;
  }

  get isOpen(): boolean {
    return this.ws?.readyState === WebSocket.OPEN;
  }

  // Messages sent while disconnected are dropped. On reconnect the server
  // sends a fresh init and the page rebuilds from it.
  send(msg: ClientMessage) {
    if (this.isOpen) this.ws!.send(JSON.stringify(msg));
  }

  subscribe(listener: Listener): () => void {
    this.listeners.add(listener);
    return () => this.listeners.delete(listener);
  }

  private open() {
    const scheme = location.protocol === "https:" ? "wss" : "ws";
    const ws = new WebSocket(`${scheme}://${location.host}/api/sessions/${this.sessionId}/ws`);
    this.ws = ws;
    ws.onmessage = (event) => {
      if (this.ws !== ws) return;
      let msg: ServerMessage;
      try {
        msg = JSON.parse(event.data);
      } catch {
        return;
      }
      if (msg.type === "init") this.retries = 0;
      this.record(msg);
      for (const listener of this.listeners) listener(msg);
    };
    ws.onclose = () => {
      if (this.ws !== ws || this.stopped) return;
      this.ws = null;
      this.onStatus("reconnecting");
      const delay = Math.min(MAX_RETRY_MS, 500 * 2 ** this.retries++);
      this.retryTimer = window.setTimeout(() => this.open(), delay);
    };
  }

  private record(msg: ServerMessage) {
    switch (msg.type) {
      case "init":
        this.generation++;
        this.init = msg;
        this.history = {};
        this.board = new Map(msg.board.map((el) => [el.id, el]));
        this.onStatus("open");
        break;
      case "updates":
        (this.history[msg.doc] ??= []).push(...msg.updates);
        break;
      case "board":
        for (const el of msg.elements) {
          const old = this.board.get(el.id);
          if (!old || newer(el, old)) this.board.set(el.id, el);
        }
        break;
    }
  }
}
