import { FormEvent, useState } from "react";
import { useNavigate } from "react-router-dom";
import { createSession, isValidSessionId, sessionPath } from "../session";

export default function StartPage() {
  const navigate = useNavigate();
  const [joinId, setJoinId] = useState("");
  const [error, setError] = useState("");
  const [starting, setStarting] = useState(false);
  const [startError, setStartError] = useState("");

  async function start() {
    setStarting(true);
    setStartError("");
    try {
      navigate(sessionPath(await createSession()));
    } catch {
      setStartError("Couldn't reach the DCode server. Try again in a moment.");
      setStarting(false);
    }
  }

  function join(event: FormEvent) {
    event.preventDefault();
    // Accept either a bare ID or a pasted session link.
    const id = joinId.trim().split("/").pop() ?? "";
    if (!isValidSessionId(id)) {
      setError("That doesn't look like a DCode session ID.");
      return;
    }
    navigate(sessionPath(id));
  }

  return (
    <main className="start">
      <h1 className="start-title">DCode</h1>
      <p className="start-tagline">Code and sketch together, in real time.</p>

      <button
        type="button"
        className="button button-primary"
        onClick={start}
        disabled={starting}
      >
        {starting ? "Starting…" : "Start a new session"}
      </button>
      {startError && (
        <p className="start-error" role="alert">
          {startError}
        </p>
      )}

      <p className="start-or">or</p>

      <form className="start-join" onSubmit={join}>
        <label htmlFor="join-id">Join with a session ID or link</label>
        <div className="start-join-row">
          <input
            id="join-id"
            type="text"
            value={joinId}
            onChange={(e) => {
              setJoinId(e.target.value);
              setError("");
            }}
            placeholder="Paste a session ID or link"
            autoComplete="off"
            spellCheck={false}
          />
          <button type="submit" className="button" disabled={!joinId.trim()}>
            Join
          </button>
        </div>
        {error && (
          <p className="start-error" role="alert">
            {error}
          </p>
        )}
      </form>
    </main>
  );
}
