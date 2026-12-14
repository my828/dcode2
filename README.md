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
server/sessions/   Session IDs and the session store (Redis, plus an in-memory store for tests)
```

### Sessions

Each DCode page is a session identified by a random, URL-safe ID that forms the
shareable link. Session state is stored in Redis under the key `sid:<id>` with
an expiry (48 hours by default) that can be extended while the page is in use.

## Development

### Client

Requires Node 18+.

```sh
cd client
npm install
npm run dev
```

### Server

Requires Go 1.22+.

```sh
cd server
go test ./...
```

The Redis store tests run only when `REDIS_ADDR` is set, for example
`REDIS_ADDR=localhost:6379 go test ./...`.

## Credits

DCode started as a 2019 project by Min Yang, Mary Huibregtse and Harshitha
Akkaraju ([my828/DCode](https://github.com/my828/DCode)). The session design
here is adapted from that project.
