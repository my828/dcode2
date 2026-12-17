// Keeps one CodeMirror editor in sync with a code document on the server,
// using CodeMirror's collab model: local edits are pushed with the version
// they're based on, and the server's ordered updates are applied as they
// arrive, rebasing any edits not yet confirmed.

import { ChangeSet, type Extension } from "@codemirror/state";
import { EditorView, ViewPlugin, type ViewUpdate } from "@codemirror/view";
import { collab, getSyncedVersion, receiveUpdates, sendableUpdates } from "@codemirror/collab";
import type { SessionConnection } from "./connection";

export function syncedDoc(conn: SessionConnection, doc: string): Extension {
  const generation = conn.generation;
  const startVersion = conn.init?.docs[doc]?.version ?? 0;

  const plugin = ViewPlugin.fromClass(
    class {
      pushing = false;
      unsubscribe: () => void;

      constructor(private view: EditorView) {
        this.unsubscribe = conn.subscribe((msg) => {
          if (conn.generation !== generation) return;
          if (msg.type === "updates" && msg.doc === doc) {
            this.catchUp();
          } else if (msg.type === "pushed" && msg.doc === doc) {
            this.pushing = false;
            this.push();
          }
        });
        // Updates may have arrived between the init and this editor mounting.
        // The view can't be updated while it's being built, so wait a tick.
        window.setTimeout(() => this.catchUp());
      }

      update(update: ViewUpdate) {
        if (update.docChanged) this.push();
      }

      catchUp() {
        if (conn.generation !== generation) return;
        const history = conn.history[doc] ?? [];
        const missing = history.slice(getSyncedVersion(this.view.state) - startVersion);
        if (missing.length > 0) {
          this.view.dispatch(
            receiveUpdates(
              this.view.state,
              missing.map((u) => ({
                clientID: u.clientID,
                changes: ChangeSet.fromJSON(u.changes),
              })),
            ),
          );
        }
        this.push();
      }

      push() {
        if (this.pushing || !conn.isOpen || conn.generation !== generation) return;
        const updates = sendableUpdates(this.view.state);
        if (updates.length === 0) return;
        this.pushing = true;
        conn.send({
          type: "push",
          doc,
          version: getSyncedVersion(this.view.state),
          updates: updates.map((u) => ({ clientID: u.clientID, changes: u.changes.toJSON() })),
        });
      }

      destroy() {
        this.unsubscribe();
      }
    },
  );

  return [collab({ startVersion }), plugin];
}
