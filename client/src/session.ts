// Session IDs match the server's format (server/sessions/id.go):
// 16 random bytes, base64url-encoded without padding (22 characters).

const ID_PATTERN = /^[A-Za-z0-9_-]{22}$/;

export function isValidSessionId(id: string): boolean {
  return ID_PATTERN.test(id);
}

// Creates a session ID in the browser. Replace this with a request to the
// server once it exposes an endpoint for creating sessions.
export function newSessionId(): string {
  const bytes = crypto.getRandomValues(new Uint8Array(16));
  const base64 = btoa(String.fromCharCode(...bytes));
  return base64.replace(/\+/g, "-").replace(/\//g, "_").replace(/=+$/, "");
}

export function sessionPath(id: string): string {
  return `/s/${id}`;
}
