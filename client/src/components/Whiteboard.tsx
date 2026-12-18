import { useEffect, useMemo, useRef } from "react";
import {
  CaptureUpdateAction,
  Excalidraw,
  reconcileElements,
  restoreElements,
} from "@excalidraw/excalidraw";
import type { ExcalidrawImperativeAPI } from "@excalidraw/excalidraw/types";
import type { OrderedExcalidrawElement } from "@excalidraw/excalidraw/element/types";
import type { RemoteExcalidrawElement } from "@excalidraw/excalidraw/data/reconcile";
import "@excalidraw/excalidraw/index.css";
import type { BoardElement, SessionConnection } from "../sync/connection";
import { useColorScheme } from "../useColorScheme";

// How often to send drawing changes. Excalidraw changes elements on every
// pointer move, so changes are gathered and sent in batches.
const SEND_INTERVAL_MS = 50;

// The shared drawing canvas. Each element has a version that goes up when it
// changes; an element is sent when its version passes the last one this
// page sent or received.
export default function Whiteboard({ conn }: { conn: SessionConnection }) {
  const theme = useColorScheme();
  const api = useRef<ExcalidrawImperativeAPI | null>(null);
  const seen = useRef(new Map<string, number>()); // element id → version
  const pending = useRef(new Map<string, BoardElement>());
  const sendTimer = useRef<number>();

  const initialData = useMemo(() => {
    const elements = restoreElements([...conn.board.values()] as never, null);
    for (const el of elements) seen.current.set(el.id, el.version);
    return { elements, scrollToContent: true };
  }, [conn]);

  function applyRemote(remote: BoardElement[]) {
    const excalidraw = api.current;
    if (!excalidraw || remote.length === 0) return;
    const restored = restoreElements(remote as never, null);
    for (const el of restored) {
      seen.current.set(el.id, Math.max(el.version, seen.current.get(el.id) ?? -1));
    }
    const merged = reconcileElements(
      excalidraw.getSceneElementsIncludingDeleted(),
      restored as RemoteExcalidrawElement[],
      excalidraw.getAppState(),
    );
    excalidraw.updateScene({ elements: merged, captureUpdate: CaptureUpdateAction.NEVER });
  }

  useEffect(() => {
    const unsubscribe = conn.subscribe((msg) => {
      if (msg.type === "board") applyRemote(msg.elements);
    });
    return () => {
      unsubscribe();
      window.clearTimeout(sendTimer.current);
    };
  }, [conn]);

  function onReady(excalidraw: ExcalidrawImperativeAPI) {
    api.current = excalidraw;
    // Elements may have arrived while the whiteboard was loading.
    window.setTimeout(() => applyRemote([...conn.board.values()]));
  }

  function onChange(elements: readonly OrderedExcalidrawElement[]) {
    for (const el of elements) {
      if (el.version > (seen.current.get(el.id) ?? -1)) {
        seen.current.set(el.id, el.version);
        pending.current.set(el.id, el);
      }
    }
    if (pending.current.size > 0 && sendTimer.current === undefined) {
      sendTimer.current = window.setTimeout(() => {
        sendTimer.current = undefined;
        conn.send({ type: "board", elements: [...pending.current.values()] });
        pending.current.clear();
      }, SEND_INTERVAL_MS);
    }
  }

  return (
    <div className="whiteboard">
      <Excalidraw
        initialData={initialData}
        excalidrawAPI={onReady}
        onChange={onChange}
        theme={theme}
      />
    </div>
  );
}
