import { useState } from "react";
import { Link } from "react-router-dom";
import Timer from "./Timer";
import type { Session } from "../sync/useSession";

export default function Nav({ sessionId, session }: { sessionId: string; session: Session }) {
  const [copied, setCopied] = useState(false);

  async function copyLink() {
    try {
      await navigator.clipboard.writeText(window.location.href);
      setCopied(true);
      setTimeout(() => setCopied(false), 2000);
    } catch {
      // Clipboard can be unavailable (e.g. insecure context); the link is still in the address bar.
    }
  }

  return (
    <nav className="nav">
      <Link to="/" className="nav-brand">
        DCode
      </Link>
      <div className="nav-actions">
        {session.status === "open" ? (
          <span className="nav-presence" title="People in this session">
            {session.peers === 1 ? "Just you" : `${session.peers} here`}
          </span>
        ) : (
          <span className="nav-presence nav-offline" role="status">
            {session.status === "connecting" ? "Connecting…" : "Reconnecting…"}
          </span>
        )}
        <Timer value={session.timer} onChange={session.setTimer} />
        <button
          type="button"
          className="button button-small"
          onClick={copyLink}
          title={`Session ${sessionId}`}
        >
          {copied ? "Copied" : "Copy link"}
        </button>
      </div>
    </nav>
  );
}
