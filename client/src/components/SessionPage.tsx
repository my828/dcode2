import { Suspense, lazy, useEffect, useRef, useState } from "react";
import type { KeyboardEvent, PointerEvent } from "react";
import { Link, Navigate, useParams } from "react-router-dom";
import Nav from "./Nav";
import CodeEditor from "./CodeEditor";
import { isValidSessionId, sessionExists } from "../session";
import { useSession } from "../sync/useSession";

// Excalidraw is large, so it loads only when a session page opens.
const Whiteboard = lazy(() => import("./Whiteboard"));

const MIN_PERCENT = 20;
const MAX_PERCENT = 80;
const KEY_STEP = 5;

function clamp(percent: number): number {
  return Math.min(MAX_PERCENT, Math.max(MIN_PERCENT, percent));
}

type Lookup = "checking" | "found" | "missing" | "offline";

export default function SessionPage() {
  const { sessionId = "" } = useParams();
  const valid = isValidSessionId(sessionId);
  const [lookup, setLookup] = useState<Lookup>("checking");

  useEffect(() => {
    if (!valid) return;
    let current = true;
    setLookup("checking");
    sessionExists(sessionId).then(
      (found) => current && setLookup(found ? "found" : "missing"),
      () => current && setLookup("offline"),
    );
    return () => {
      current = false;
    };
  }, [sessionId, valid]);

  if (!valid) {
    return <Navigate to="/" replace />;
  }
  if (lookup === "found") {
    return <Workspace key={sessionId} sessionId={sessionId} />;
  }
  return (
    <main className="start">
      {lookup === "checking" ? (
        <p className="start-tagline">Opening session…</p>
      ) : (
        <>
          <h1 className="start-title">
            {lookup === "missing" ? "Session not found" : "Can't reach DCode"}
          </h1>
          <p className="start-tagline">
            {lookup === "missing"
              ? "This session doesn't exist, or it expired after 48 hours without use."
              : "The DCode server isn't responding. Try again in a moment."}
          </p>
          <Link to="/" className="button button-primary">
            Start a new session
          </Link>
        </>
      )}
    </main>
  );
}

function Workspace({ sessionId }: { sessionId: string }) {
  const session = useSession(sessionId);
  const panes = useRef<HTMLElement>(null);
  const [split, setSplit] = useState(50);
  const [dragging, setDragging] = useState(false);

  function onPointerDown(e: PointerEvent<HTMLDivElement>) {
    e.currentTarget.setPointerCapture(e.pointerId);
    setDragging(true);
  }

  function onPointerMove(e: PointerEvent<HTMLDivElement>) {
    if (!dragging || !panes.current) return;
    const box = panes.current.getBoundingClientRect();
    setSplit(clamp(((e.clientX - box.left) / box.width) * 100));
  }

  function onKeyDown(e: KeyboardEvent<HTMLDivElement>) {
    if (e.key === "ArrowLeft") setSplit((s) => clamp(s - KEY_STEP));
    else if (e.key === "ArrowRight") setSplit((s) => clamp(s + KEY_STEP));
    else return;
    e.preventDefault();
  }

  return (
    <div className="session">
      <Nav sessionId={sessionId} session={session} />
      <main
        ref={panes}
        className={dragging ? "session-panes dragging" : "session-panes"}
        style={{ gridTemplateColumns: `${split}fr auto ${100 - split}fr` }}
      >
        <section className="pane" aria-label="Whiteboard">
          <div className="pane-body">
            {session.generation === 0 ? (
              <div className="pane-placeholder">Connecting…</div>
            ) : (
              <Suspense fallback={<div className="pane-placeholder">Loading whiteboard…</div>}>
                <Whiteboard key={session.generation} conn={session.conn} />
              </Suspense>
            )}
          </div>
        </section>
        <div
          className="divider"
          role="separator"
          aria-orientation="vertical"
          aria-label="Resize whiteboard and code"
          aria-valuenow={Math.round(split)}
          aria-valuemin={MIN_PERCENT}
          aria-valuemax={MAX_PERCENT}
          tabIndex={0}
          onPointerDown={onPointerDown}
          onPointerMove={onPointerMove}
          onPointerUp={() => setDragging(false)}
          onPointerCancel={() => setDragging(false)}
          onKeyDown={onKeyDown}
        />
        <section className="pane" aria-label="Code">
          <div className="pane-body pane-code">
            {session.generation === 0 ? (
              <div className="pane-placeholder">Connecting…</div>
            ) : (
              <CodeEditor session={session} />
            )}
          </div>
        </section>
      </main>
    </div>
  );
}
