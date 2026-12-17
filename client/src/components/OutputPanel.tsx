import { useEffect, useRef } from "react";

export type OutputLine = { text: string; stream: "stdout" | "stderr" };

export default function OutputPanel({
  lines,
  status,
  onClear,
}: {
  lines: OutputLine[];
  status: string;
  onClear: () => void;
}) {
  const end = useRef<HTMLDivElement>(null);

  // Keep the newest output in view.
  useEffect(() => {
    end.current?.scrollIntoView({ block: "end" });
  }, [lines]);

  return (
    <section className="output" aria-label="Output">
      <header className="output-header">
        <span className="output-title">Output</span>
        <span className="output-status" role="status">
          {status}
        </span>
        <button
          type="button"
          className="output-clear"
          onClick={onClear}
          disabled={lines.length === 0}
        >
          Clear
        </button>
      </header>
      <pre className="output-body">
        {lines.length === 0 ? (
          <span className="output-empty">Press Run to see your program's output here.</span>
        ) : (
          lines.map((line, i) => (
            <span key={i} className={line.stream === "stderr" ? "output-error" : undefined}>
              {line.text}
            </span>
          ))
        )}
        <div ref={end} />
      </pre>
    </section>
  );
}
