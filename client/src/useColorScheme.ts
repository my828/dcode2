import { useEffect, useState } from "react";

const query = "(prefers-color-scheme: dark)";

// Returns the system color scheme and updates when it changes.
export function useColorScheme(): "light" | "dark" {
  const [dark, setDark] = useState(() => window.matchMedia(query).matches);

  useEffect(() => {
    const media = window.matchMedia(query);
    const onChange = (e: MediaQueryListEvent) => setDark(e.matches);
    media.addEventListener("change", onChange);
    return () => media.removeEventListener("change", onChange);
  }, []);

  return dark ? "dark" : "light";
}
