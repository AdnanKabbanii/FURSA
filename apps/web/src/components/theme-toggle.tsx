"use client";

import { useSyncExternalStore, type MouseEvent } from "react";
import { Icon } from "./icon";

export const themeStorageKey = "fursa-theme";

// Runs in <head> before first paint so a stored choice never flashes the
// wrong theme. Without a stored choice the CSS follows the system setting.
// The choice is kept in localStorage and mirrored in a cookie, so it still
// survives a reload when storage is blocked. The script also sets the colour
// scheme inline so the first paint is never the wrong colour.
export const themeInitScript = `(function(){var t=null;try{t=localStorage.getItem("${themeStorageKey}")}catch(e){}if(t!=="dark"&&t!=="light"){var m=document.cookie.match(/(?:^|; )${themeStorageKey}=(dark|light)/);t=m?m[1]:null}if(t){var d=document.documentElement;d.dataset.theme=t;d.style.colorScheme=t}})()`;

function storeTheme(theme: Theme | null) {
  try {
    if (theme) localStorage.setItem(themeStorageKey, theme);
    else localStorage.removeItem(themeStorageKey);
  } catch {
    // Storage can be unavailable (private mode); the cookie below still keeps the choice.
  }
  document.cookie = themeStorageKey + "=" + (theme ?? "") + "; path=/; max-age=" + (theme ? 31536000 : 0) + "; samesite=lax";
}

type Theme = "light" | "dark";

function resolvedTheme(): Theme {
  const chosen = document.documentElement.dataset.theme;
  if (chosen === "dark" || chosen === "light") return chosen;
  return window.matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light";
}

function subscribe(onChange: () => void) {
  const media = window.matchMedia("(prefers-color-scheme: dark)");
  const observer = new MutationObserver(onChange);
  observer.observe(document.documentElement, { attributes: true, attributeFilter: ["data-theme"] });
  media.addEventListener("change", onChange);
  return () => {
    observer.disconnect();
    media.removeEventListener("change", onChange);
  };
}

export function ThemeToggle({ toDark, toLight }: { toDark: string; toLight: string }) {
  // The server cannot know the visitor's theme; it renders the light state
  // and React swaps to the real value right after hydration.
  const theme = useSyncExternalStore(subscribe, resolvedTheme, () => "light" as Theme);
  const next: Theme = theme === "dark" ? "light" : "dark";
  const label = next === "dark" ? toDark : toLight;

  // The device setting is the default. Choosing the theme the device already
  // uses clears the override, so the site follows the device again.
  function toggle(e: MouseEvent<HTMLButtonElement>) {
    const device: Theme = window.matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light";
    const apply = () => {
      const root = document.documentElement;
      if (next === device) {
        delete root.dataset.theme;
        root.style.removeProperty("color-scheme");
        storeTheme(null);
      } else {
        root.dataset.theme = next;
        root.style.colorScheme = next;
        storeTheme(next);
      }
    };
    // The new theme grows as a circle from the button. Browsers without View
    // Transitions, and visitors who prefer reduced motion, switch instantly.
    if (!document.startViewTransition || window.matchMedia("(prefers-reduced-motion: reduce)").matches) {
      apply();
      return;
    }
    const rect = e.currentTarget.getBoundingClientRect();
    const root = document.documentElement;
    root.style.setProperty("--vt-x", rect.left + rect.width / 2 + "px");
    root.style.setProperty("--vt-y", rect.top + rect.height / 2 + "px");
    document.startViewTransition(apply).finished.finally(() => {
      root.style.removeProperty("--vt-x");
      root.style.removeProperty("--vt-y");
    });
  }

  return (
    <button type="button" className="theme-toggle" onClick={toggle} aria-label={label} title={label}>
      <Icon key={theme} name={theme === "dark" ? "sun" : "moon"} className="theme-icon" />
    </button>
  );
}
