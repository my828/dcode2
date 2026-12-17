# DCode

## Motivation

Programming often involves brainstorming, drawing out algorithms and visualizing
code. When one programmer is explaining their logic to others, it usually helps
to draw it out. Today's collaborative coding tools mostly offer live code
editing and video chat. DCode aims to give visual learners a better experience
when coding together.

## What

DCode is similar to CodeShare or CoderPad, but with a built-in canvas for
sketching scratch work next to the code.

- **Start page:** start a new DCode session, or join an existing one by its
  session ID.
- **Session page:** a shared canvas on the left and a code editor on the right.
  Anyone with the session link sees the same page and edits it in real time.

## Project structure

```
client/            React + TypeScript (Vite) front end
client/src/sync/   The WebSocket connection and the code editor's sync
server/cmd/dcode/  The server program
server/api/        HTTP API and WebSocket endpoint
server/room/       Live sessions: relays and merges changes between browsers
server/sessions/   Session IDs and the session store (Redis, plus an in-memory store)
```

### Sessions

Each DCode page is a session identified by a random, URL-safe ID that forms the
shareable link. Session state is stored in Redis under the key `sid:<id>` with
an expiry (48 hours by default) that can be extended while the page is in use.

### Real-time sync

Each open session page keeps a WebSocket to `/api/sessions/<id>/ws`. The
server holds a room per open session and sends every change to everyone in it:

- **Code** uses CodeMirror's collab model. The server orders edits, so two
  people typing at once both keep their changes.
- **Whiteboard** elements merge by Excalidraw's rule: the higher version of an
  element wins.
- **Language and timer** are shared: whoever changes them changes them for
  everyone.

Running code stays in each browser, so each person sees their own output.
A room saves to the store two seconds after a change, and when the last
person leaves.

## Development

### Server

Requires Go 1.22+.

```sh
cd server
go run ./cmd/dcode     # listens on :8080
go test ./...
```

Without `REDIS_ADDR` the server keeps sessions in memory, so they are lost
when it restarts. Settings, all optional:

| Variable          | Meaning                                                    |
| ----------------- | ---------------------------------------------------------- |
| `PORT`            | Port to listen on (default 8080)                           |
| `REDIS_ADDR`      | Redis address (`localhost:6379`) or `redis://` URL         |
| `STATIC_DIR`      | Built client to serve, such as `../client/dist`            |
| `ALLOWED_ORIGINS` | Other hosts whose pages may connect, comma-separated       |

### Client

Requires Node 18+. Start the server first: in development, Vite forwards
`/api` to it on port 8080.

```sh
cd client
npm install
npm run dev
```

### Running it as one app

Build the client and let the server serve it:

```sh
cd client && npm run build
cd ../server && STATIC_DIR=../client/dist go run ./cmd/dcode
```

The Redis store tests run only when `REDIS_ADDR` is set, for example
`REDIS_ADDR=localhost:6379 go test ./...`.

## Credits

DCode started as a 2019 project by Min Yang, Mary Huibregtse and Harshitha
Akkaraju ([my828/DCode](https://github.com/my828/DCode)). The session design
here is adapted from that project.
