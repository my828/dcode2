import { useEffect, useMemo, useRef, useState } from "react";
import CodeMirror from "@uiw/react-codemirror";
import { keymap } from "@codemirror/view";
import { Prec } from "@codemirror/state";
import { python } from "@codemirror/lang-python";
import { javascript } from "@codemirror/lang-javascript";
import { load, save } from "../storage";
import { run, TIME_LIMIT_MS } from "../run/runner";
import OutputPanel, { type OutputLine } from "./OutputPanel";

const isMac = /Mac|iPhone|iPad/.test(navigator.platform);
const RUN_SHORTCUT = isMac ? "⌘↵" : "Ctrl+Enter";

const LANGUAGES = {
  python: { label: "Python", extension: () => python() },
  javascript: { label: "JavaScript", extension: () => javascript() },
} as const;

type Language = keyof typeof LANGUAGES;

const STARTER_CODE: Record<Language, string> = {
  python: `def bubble_sort(nums):
    for i in range(len(nums)):
        for j in range(len(nums) - 1 - i):
            if nums[j] > nums[j + 1]:
                nums[j], nums[j + 1] = nums[j + 1], nums[j]
    return nums

print(bubble_sort([5, 2, 9, 1, 7]))
`,
  javascript: `function bubbleSort(nums) {
  for (let i = 0; i < nums.length; i++) {
    for (let j = 0; j < nums.length - 1 - i; j++) {
      if (nums[j] > nums[j + 1]) {
        [nums[j], nums[j + 1]] = [nums[j + 1], nums[j]];
      }
    }
  }
  return nums;
}

console.log(bubbleSort([5, 2, 9, 1, 7]));
`,
};

function isLanguage(value: string | null): value is Language {
  return value !== null && value in LANGUAGES;
}

// Each language keeps its own code, saved under "code:<language>".
function loadCode(sessionId: string, language: Language): string {
  return load(sessionId, `code:${language}`) ?? STARTER_CODE[language];
}

export default function CodeEditor({ sessionId }: { sessionId: string }) {
  const [language, setLanguage] = useState<Language>(() => {
    const saved = load(sessionId, "language");
    return isLanguage(saved) ? saved : "python";
  });
  const [code, setCode] = useState(() => loadCode(sessionId, language));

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

  const extensions = useMemo(
    () => [
      LANGUAGES[language].extension(),
      Prec.highest(
        keymap.of([{ key: "Mod-Enter", run: () => (startRunRef.current(), true) }]),
      ),
    ],
    [language],
  );

  // Switching languages shows that language's own code; the code being left
  // is already saved by changeCode.
  function changeLanguage(next: Language) {
    setLanguage(next);
    save(sessionId, "language", next);
    setCode(loadCode(sessionId, next));
    setOutput([]);
    setStatus("");
  }

  function changeCode(value: string) {
    setCode(value);
    save(sessionId, `code:${language}`, value);
  }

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
      <CodeMirror
        className="code-mirror"
        value={code}
        onChange={changeCode}
        extensions={extensions}
        theme="dark"
        height="100%"
        aria-label="Code editor"
      />
      <OutputPanel lines={output} status={status} onClear={() => setOutput([])} />
    </div>
  );
}
