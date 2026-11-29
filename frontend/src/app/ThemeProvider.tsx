import { useEffect, type ReactNode } from "react";

function applyTheme(theme: string) {
  const resolved = theme === "high-contrast" ? "light" : theme;
  const dark =
    resolved === "dark" ||
    (resolved === "system" && matchMedia("(prefers-color-scheme: dark)").matches);
  const root = document.documentElement;
  root.classList.add("od", "od-app");
  root.classList.toggle("dark", dark);
  root.setAttribute("data-mode", dark ? "dark" : "light");
  root.removeAttribute("data-contrast");
}

export function ThemeProvider({ children }: { children: ReactNode }) {
  useEffect(() => {
    const media = matchMedia("(prefers-color-scheme: dark)");
    const update = () => {
      const stored = localStorage.getItem("theme") ?? "system";
      if (stored === "high-contrast") localStorage.setItem("theme", "light");
      applyTheme(stored === "high-contrast" ? "light" : stored);
    };
    update();
    media.addEventListener("change", update);
    window.addEventListener("themechange", update);
    return () => {
      media.removeEventListener("change", update);
      window.removeEventListener("themechange", update);
    };
  }, []);
  return children;
}
