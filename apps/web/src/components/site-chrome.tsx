"use client";

import { useSelectedLayoutSegment } from "next/navigation";
import type { ReactNode } from "react";

// The workspace (/[locale]/app) has its own header and full-width layout;
// the public header, footer and centred column belong to the public pages.
function useInApp() {
  return useSelectedLayoutSegment() === "app";
}

export function PublicOnly({ children }: { children: ReactNode }) {
  return useInApp() ? null : children;
}

export function SiteMain({ children }: { children: ReactNode }) {
  return <main id="main" className={useInApp() ? "app-main" : "shell site-main"} tabIndex={-1}>{children}</main>;
}
