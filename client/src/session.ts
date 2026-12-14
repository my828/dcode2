// Session IDs match the server's format (server/sessions/id.go):
// 6 characters from A-Z, a-z and 0-9.

const ALPHABET = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789";
const ID_LENGTH = 6;
const ID_PATTERN = /^[A-Za-z0-9]{6}$/;

// The largest multiple of the alphabet size that fits in a byte. Random bytes
// at or above it are skipped so every character is equally likely.
const MAX_UNBIASED = 256 - (256 % ALPHABET.length);

export function isValidSessionId(id: string): boolean {
  return ID_PATTERN.test(id);
}

// Creates a session ID in the browser. Replace this with a request to the
// server once it exposes an endpoint for creating sessions; the server also
// makes sure a new ID isn't already in use.
export function newSessionId(): string {
  let id = "";
  while (id.length < ID_LENGTH) {
    for (const b of crypto.getRandomValues(new Uint8Array(ID_LENGTH * 2))) {
      if (b < MAX_UNBIASED && id.length < ID_LENGTH) {
        id += ALPHABET[b % ALPHABET.length];
      }
    }
  }
  return id;
}

export function sessionPath(id: string): string {
  return `/s/${id}`;
}
