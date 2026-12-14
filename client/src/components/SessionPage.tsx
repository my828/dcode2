import { Navigate, useParams } from "react-router-dom";
import Nav from "./Nav";
import { isValidSessionId } from "../session";

export default function SessionPage() {
  const { sessionId = "" } = useParams();
  if (!isValidSessionId(sessionId)) {
    return <Navigate to="/" replace />;
  }

  return (
    <div className="session">
      <Nav sessionId={sessionId} />
      <main className="session-panes">
        <section className="pane" aria-label="Canvas">
          <header className="pane-header">Canvas</header>
          {/* Shared drawing canvas goes here. */}
          <div className="pane-body pane-placeholder">Canvas</div>
        </section>
        <section className="pane" aria-label="Code editor">
          <header className="pane-header">Code</header>
          {/* Shared code editor goes here. */}
          <div className="pane-body pane-placeholder pane-code">Editor</div>
        </section>
      </main>
    </div>
  );
}
