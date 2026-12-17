// Session IDs match the server's format (server/sessions/id.go):
// 6 characters from A-Z, a-z and 0-9.

const ID_PATTERN = /^[A-Za-z0-9]{6}$/;

export function isValidSessionId(id: string): boolean {
  return ID_PATTERN.test(id);
}

export function sessionPath(id: string): string {
  return `/s/${id}`;
}

// Asks the server for a new session and returns its ID.
export async function createSession(): Promise<string> {
  const res = await fetch("/api/sessions", { method: "POST" });
  if (!res.ok) throw new Error(`creating a session: ${res.status}`);
  const { id } = await res.json();
  return id;
}

// Reports whether the session exists. Throws if the server can't be reached.
export async function sessionExists(id: string): Promise<boolean> {
  const res = await fetch(`/api/sessions/${id}`);
  if (res.status === 404) return false;
  if (!res.ok) throw new Error(`loading session: ${res.status}`);
  return true;
}
