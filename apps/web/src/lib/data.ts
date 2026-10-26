import "server-only";
import { cacheLife, cacheTag } from "next/cache";
import { getCoverage, getMarketContext, getPlans, getSources } from "./api";

// Cached reads for public pages. Market context changes monthly at most;
// the source registry is tagged so a revocation can be pushed out with
// revalidateTag("sources") instead of waiting for expiry.

export async function coverage() {
  "use cache";
  cacheLife("hours");
  cacheTag("sources", "coverage");
  return getCoverage();
}

export async function marketContext(country: string) {
  "use cache";
  cacheLife("hours");
  cacheTag("sources", `market:${country}`);
  return getMarketContext(country);
}

export async function sourceRegistry() {
  "use cache";
  cacheLife("hours");
  cacheTag("sources");
  return getSources();
}

export async function plans() {
  "use cache";
  cacheLife("hours");
  cacheTag("plans");
  return getPlans();
}
