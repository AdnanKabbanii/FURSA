import { Suspense } from "react";
import { ProjectView } from "@/components/app/project-view";

export const instant = false;

// The project id travels in the query string (?id=) rather than a dynamic
// segment: one static shell serves every private project, so no per-project
// page is ever prerendered or cached on the server.
export default function Page() {
  return (
    <Suspense fallback={null}>
      <ProjectView />
    </Suspense>
  );
}
