// Saves each session's work in this browser's localStorage, so a refresh
// doesn't lose it. This is a stand-in until the server syncs sessions in
// real time; it is not shared with other people.

const PREFIX = "dcode";

function key(sessionId: string, name: string): string {
  return `${PREFIX}:${sessionId}:${name}`;
}

export function load(sessionId: string, name: string): string | null {
  try {
    return localStorage.getItem(key(sessionId, name));
  } catch {
    return null;
  }
}

export function save(sessionId: string, name: string, value: string): void {
  try {
    localStorage.setItem(key(sessionId, name), value);
  } catch {
    // Storage can be full or disabled (e.g. private mode); work continues unsaved.
  }
}
