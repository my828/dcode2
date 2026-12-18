import { useEffect, useState } from "react";
import { SessionConnection, type Status } from "./connection";

export type Session = {
  conn: SessionConnection;
  status: Status;
  // Changes when the server sends a fresh state (on connect and reconnect);
  // the page rebuilds its editors from it.
  generation: number;
  peers: number;
  language: string;
  setLanguage(language: string): void;
  timer: unknown;
  setTimer(timer: unknown): void;
};

// Connects to a session and exposes its shared state.
export function useSession(sessionId: string): Session {
  const [status, setStatus] = useState<Status>("connecting");
  const [conn] = useState(() => new SessionConnection(sessionId, setStatus));
  const [generation, setGeneration] = useState(0);
  const [peers, setPeers] = useState(1);
  const [language, setLanguageState] = useState("python");
  const [timer, setTimerState] = useState<unknown>(null);

  useEffect(() => {
    const unsubscribe = conn.subscribe((msg) => {
      switch (msg.type) {
        case "init":
          setGeneration(conn.generation);
          setPeers(msg.peers);
          setLanguageState(msg.language);
          setTimerState(msg.timer);
          break;
        case "peers":
          setPeers(msg.count);
          break;
        case "set":
          if (msg.key === "language" && typeof msg.value === "string") setLanguageState(msg.value);
          if (msg.key === "timer") setTimerState(msg.value);
          break;
      }
    });
    conn.start();
    return () => {
      unsubscribe();
      conn.stop();
    };
  }, [conn]);

  return {
    conn,
    status,
    generation,
    peers,
    language,
    setLanguage(next) {
      setLanguageState(next);
      conn.send({ type: "set", key: "language", value: next });
    },
    timer,
    setTimer(next) {
      setTimerState(next);
      conn.send({ type: "set", key: "timer", value: next });
    },
  };
}
