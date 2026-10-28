import { Suspense } from "react";
import { TestTracker } from "@/components/app/test-tracker";

export const instant = false;

// The test id travels in the query string (?id=) so one static shell serves
// every private test; nothing is prerendered per test.
export default function Page() {
  return (
    <Suspense fallback={null}>
      <TestTracker />
    </Suspense>
  );
}
