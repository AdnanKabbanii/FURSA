import { cacheLife } from "next/cache";

// The year is cached so it is computed once per revalidation window instead of
// reading the clock during prerender.
export async function CopyrightYear() {
  "use cache";
  cacheLife("days");
  return <>{new Date().getFullYear()}</>;
}
