import { useEffect, useState } from "react";

// 0 means a stopwatch that counts up; anything else is a countdown, in minutes.
const PRESETS = [0, 5, 15, 30, 45, 60];

type TimerState = {
  minutes: number; // which preset is chosen
  elapsedMs: number; // time counted before the current run
  runningSince: number | null; // Date.now() when started, or null when paused
};

const STOPPED: TimerState = { minutes: 0, elapsedMs: 0, runningSince: null };

// The timer's state comes from the server, which accepts any object, so
// check its shape before using it.
function parseState(value: unknown): TimerState {
  const v = value as Partial<TimerState> | null;
  if (
    v &&
    typeof v === "object" &&
    PRESETS.includes(v.minutes as number) &&
    typeof v.elapsedMs === "number" &&
    (v.runningSince === null || typeof v.runningSince === "number")
  ) {
    return v as TimerState;
  }
  return STOPPED;
}

function elapsed(state: TimerState, now: number): number {
  return state.elapsedMs + (state.runningSince === null ? 0 : now - state.runningSince);
}

function format(ms: number): string {
  const total = Math.floor(ms / 1000);
  const h = Math.floor(total / 3600);
  const m = Math.floor((total % 3600) / 60);
  const s = total % 60;
  const mmss = `${String(m).padStart(2, "0")}:${String(s).padStart(2, "0")}`;
  return h > 0 ? `${h}:${mmss}` : mmss;
}

// The timer is shared: starting, pausing or resetting it does so for
// everyone in the session. Times are compared with each browser's clock.
export default function Timer({
  value,
  onChange,
}: {
  value: unknown;
  onChange: (next: TimerState) => void;
}) {
  const state = parseState(value);
  const [now, setNow] = useState(Date.now);

  const running = state.runningSince !== null;
  const durationMs = state.minutes * 60_000;
  const countdown = state.minutes > 0;
  const spent = elapsed(state, now);
  const done = countdown && spent >= durationMs;
  const shownMs = countdown ? Math.max(0, durationMs - spent) : spent;

  function update(next: TimerState) {
    setNow(Date.now());
    onChange(next);
  }

  // Tick while running.
  useEffect(() => {
    if (!running) return;
    const id = window.setInterval(() => setNow(Date.now()), 250);
    return () => window.clearInterval(id);
  }, [running]);

  // A countdown stops itself when it reaches zero.
  useEffect(() => {
    if (running && done) {
      update({ ...state, elapsedMs: durationMs, runningSince: null });
    }
  });

  function toggle() {
    const t = Date.now();
    if (running) {
      update({ ...state, elapsedMs: elapsed(state, t), runningSince: null });
    } else if (done) {
      update({ ...state, elapsedMs: 0, runningSince: t }); // start the countdown over
    } else {
      update({ ...state, runningSince: t });
    }
  }

  return (
    <div className={done ? "timer timer-done" : "timer"} role="group" aria-label="Timer">
      <label htmlFor="timer-preset" className="visually-hidden">
        Timer mode
      </label>
      <select
        id="timer-preset"
        className="timer-preset"
        value={state.minutes}
        onChange={(e) => update({ ...STOPPED, minutes: Number(e.target.value) })}
      >
        {PRESETS.map((m) => (
          <option key={m} value={m}>
            {m === 0 ? "Stopwatch" : `${m} min`}
          </option>
        ))}
      </select>
      <span className="timer-time" aria-live={done ? "assertive" : "off"}>
        {done ? "Time's up" : format(shownMs)}
      </span>
      <button type="button" className="button button-small" onClick={toggle}>
        {running ? "Pause" : spent > 0 && !done ? "Resume" : "Start"}
      </button>
      <button
        type="button"
        className="button button-small"
        onClick={() => update({ ...STOPPED, minutes: state.minutes })}
        disabled={spent === 0 && !running}
      >
        Reset
      </button>
    </div>
  );
}
