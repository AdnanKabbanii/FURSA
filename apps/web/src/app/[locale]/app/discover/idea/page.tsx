import { Suspense } from "react";
import { IdeaWorkbench } from "@/components/app/idea-workbench";

export const instant = false;

// The batch and starter travel in the query string (?batch=&i=) so one static
// shell serves every private starting point; nothing is prerendered per idea.
export default function Page() {
  return (
    <Suspense fallback={null}>
      <IdeaWorkbench />
    </Suspense>
  );
}
