import { useMemo, useState } from "react";
import CodeMirror from "@uiw/react-codemirror";
import { python } from "@codemirror/lang-python";
import { javascript } from "@codemirror/lang-javascript";
import { load, save } from "../storage";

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

export default function CodeEditor({ sessionId }: { sessionId: string }) {
  const [language, setLanguage] = useState<Language>(() => {
    const saved = load(sessionId, "language");
    return isLanguage(saved) ? saved : "python";
  });
  const [code, setCode] = useState(
    () => load(sessionId, "code") ?? STARTER_CODE[language],
  );

  const extensions = useMemo(() => [LANGUAGES[language].extension()], [language]);

  function changeLanguage(next: Language) {
    setLanguage(next);
    save(sessionId, "language", next);
    // Swap in the other language's example only if the starter code is untouched.
    if (code === STARTER_CODE[language]) {
      setCode(STARTER_CODE[next]);
      save(sessionId, "code", STARTER_CODE[next]);
    }
  }

  function changeCode(value: string) {
    setCode(value);
    save(sessionId, "code", value);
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
        >
          {Object.entries(LANGUAGES).map(([value, { label }]) => (
            <option key={value} value={value}>
              {label}
            </option>
          ))}
        </select>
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
    </div>
  );
}
