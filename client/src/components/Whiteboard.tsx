import { useEffect, useMemo, useRef } from "react";
import {
  Excalidraw,
  getNonDeletedElements,
  getSceneVersion,
  restoreElements,
} from "@excalidraw/excalidraw";
import "@excalidraw/excalidraw/index.css";
import { load, save } from "../storage";
import { useColorScheme } from "../useColorScheme";

type Elements = Parameters<typeof getSceneVersion>[0];

const SAVE_DELAY_MS = 500;

// The shared drawing canvas. Excalidraw calls onChange on every pointer move,
// so saving waits until the drawing actually changes and then pauses briefly.
export default function Whiteboard({ sessionId }: { sessionId: string }) {
  const theme = useColorScheme();
  const lastVersion = useRef(-1);
  const timer = useRef<number>();

  const initialData = useMemo(() => {
    const saved = load(sessionId, "board");
    if (!saved) return null;
    try {
      const elements = restoreElements(JSON.parse(saved), null);
      lastVersion.current = getSceneVersion(elements);
      return { elements, scrollToContent: true };
    } catch {
      return null;
    }
  }, [sessionId]);

  useEffect(() => () => window.clearTimeout(timer.current), []);

  function onChange(elements: Elements) {
    const version = getSceneVersion(elements);
    if (version === lastVersion.current) return;
    lastVersion.current = version;

    window.clearTimeout(timer.current);
    timer.current = window.setTimeout(() => {
      save(sessionId, "board", JSON.stringify(getNonDeletedElements(elements)));
    }, SAVE_DELAY_MS);
  }

  return (
    <div className="whiteboard">
      <Excalidraw initialData={initialData} onChange={onChange} theme={theme} />
    </div>
  );
}
