import { useState } from "react";
import { Link } from "react-router-dom";
import Timer from "./Timer";

export default function Nav({ sessionId }: { sessionId: string }) {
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
        <Timer sessionId={sessionId} />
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
