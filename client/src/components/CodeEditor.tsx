import { useEffect, useMemo, useRef, useState } from "react";
import CodeMirror from "@uiw/react-codemirror";
import { EditorView, keymap } from "@codemirror/view";
import { Prec, type Extension } from "@codemirror/state";
import { python } from "@codemirror/lang-python";
import { javascript } from "@codemirror/lang-javascript";
import type { Session } from "../sync/useSession";
import { syncedDoc } from "../sync/collab";
import { run, TIME_LIMIT_MS } from "../run/runner";
import OutputPanel, { type OutputLine } from "./OutputPanel";

const isMac = /Mac|iPhone|iPad/.test(navigator.platform);
const RUN_SHORTCUT = isMac ? "⌘↵" : "Ctrl+Enter";

const LANGUAGES = {
  python: { label: "Python", extension: () => python() },
  javascript: { label: "JavaScript", extension: () => javascript() },
} as const;

type Language = keyof typeof LANGUAGES;

function isLanguage(value: string): value is Language {
  return value in LANGUAGES;
}

// The editor for one language, kept in sync with the server. Both languages'
// editors stay mounted, so each keeps receiving edits while hidden.
function LanguageEditor({
  session,
  language,
  hidden,
  runKeymap,
  onView,
}: {
  session: Session;
  language: Language;
  hidden: boolean;
  runKeymap: Extension;
  onView: (view: EditorView) => void;
}) {
  const { conn } = session;
  // Built once per mount: the editor is remounted for each new server state.
  const [initialText] = useState(() => conn.init?.docs[language]?.text ?? "");
  const extensions = useMemo(
    () => [LANGUAGES[language].extension(), runKeymap, syncedDoc(conn, language)],
    [conn, language, runKeymap],
  );
  return (
    <CodeMirror
      className="code-mirror"
      hidden={hidden}
      value={initialText}
      onCreateEditor={onView}
      extensions={extensions}
      theme="dark"
      height="100%"
      aria-label={`${LANGUAGES[language].label} code`}
    />
  );
}

export default function CodeEditor({ session }: { session: Session }) {
  const language: Language = isLanguage(session.language) ? session.language : "python";
  const views = useRef<Partial<Record<Language, EditorView>>>({});

  const [output, setOutput] = useState<OutputLine[]>([]);
  const [status, setStatus] = useState("");
  const [running, setRunning] = useState(false);
  const stopRun = useRef<(() => void) | null>(null);

  // Stop a run that's still going when the page closes.
  useEffect(() => () => stopRun.current?.(), []);

  function startRun() {
    if (stopRun.current) return;
    const started = { at: 0 };
    setOutput([]);
    setRunning(true);
    setStatus("Running…");
    const code = views.current[language]?.state.doc.toString() ?? "";
    stopRun.current = run(language, code, {
      onLoading: () => setStatus("Loading Python… (first run only)"),
      onStarted: () => {
        started.at = performance.now();
        setStatus("Running…");
      },
      onOutput: (text, stream) => setOutput((lines) => [...lines, { text, stream }]),
      onDone: (result) => {
        stopRun.current = null;
        setRunning(false);
        const seconds = ((performance.now() - started.at) / 1000).toFixed(2);
        setStatus(
          {
            ok: `Finished in ${seconds}s`,
            error: "Finished with an error",
            timeout: `Stopped: took longer than ${TIME_LIMIT_MS / 1000}s`,
            stopped: "Stopped",
          }[result],
        );
      },
    });
  }

  // The keymap is built once, so it reads the latest startRun through a ref.
  const startRunRef = useRef(startRun);
  startRunRef.current = startRun;

  const runKeymap = useMemo(
    () =>
      Prec.highest(keymap.of([{ key: "Mod-Enter", run: () => (startRunRef.current(), true) }])),
    [],
  );

  // The language is shared: switching it switches it for everyone.
  function changeLanguage(next: Language) {
    session.setLanguage(next);
  }

  // Clear the output when the language changes, here or for someone else.
  // A hidden editor may have missed size changes, so remeasure it.
  useEffect(() => {
    setOutput([]);
    setStatus("");
    views.current[language]?.requestMeasure();
  }, [language]);

  return (
    <div className="code-editor">
      <div className="code-toolbar">
        <label htmlFor="language" className="visually-hidden">
          Language
        </label>
        <select
          id="language"
          className="code-language"
          value={language}
          onChange={(e) => changeLanguage(e.target.value as Language)}
          disabled={running}
        >
          {Object.entries(LANGUAGES).map(([value, { label }]) => (
            <option key={value} value={value}>
              {label}
            </option>
          ))}
        </select>
        {running ? (
          <button
            type="button"
            className="button button-small run-button run-stop"
            onClick={() => stopRun.current?.()}
          >
            ■ Stop
          </button>
        ) : (
          <button
            type="button"
            className="button button-small run-button"
            onClick={startRun}
            title={`Run (${RUN_SHORTCUT})`}
          >
            ▶ Run <kbd>{RUN_SHORTCUT}</kbd>
          </button>
        )}
      </div>
      {(Object.keys(LANGUAGES) as Language[]).map((lang) => (
        <LanguageEditor
          key={`${lang}:${session.generation}`}
          session={session}
          language={lang}
          hidden={lang !== language}
          runKeymap={runKeymap}
          onView={(view) => (views.current[lang] = view)}
        />
      ))}
      <OutputPanel lines={output} status={status} onClear={() => setOutput([])} />
    </div>
  );
}
