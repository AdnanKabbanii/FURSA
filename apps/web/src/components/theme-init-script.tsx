"use client";

import { themeInitScript } from "./theme-toggle";

// React 19 warns when the client renders a <script>. On the client the tag is
// given a non-executable type so React skips the warning; the server-rendered
// tag has already run before first paint, so nothing is lost.
export function ThemeInitScript() {
  return (
    <script
      suppressHydrationWarning
      type={typeof window === "undefined" ? undefined : "application/json"}
      dangerouslySetInnerHTML={{ __html: themeInitScript }}
    />
  );
}
