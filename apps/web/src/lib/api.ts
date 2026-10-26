import "server-only";

// Response shapes mirror services/api/internal/httpapi. Decimal values arrive
// as strings so provider precision is never rounded in transit.

export type CoverageStatus = "pilot" | "discovery" | "none";

export interface Market {
  country_code: string;
  label_en: string;
  label_ar: string;
  coverage_status: CoverageStatus;
  currency_default: string;
  indicators_with_data?: number;
}

export interface Coverage {
  markets: Market[];
  published_reports: number;
  methodology_version: string;
}

export interface Point {
  period: string;
  value: string | null;
  is_projection: boolean;
}

export interface IndicatorSeries {
  id: string;
  label_en: string;
  label_ar: string;
  unit: "usd" | "percent" | "people" | "count" | "per_100_people";
  category: string;
  caveat_en: string;
  caveat_ar: string;
  source_id: string;
  license: string | null;
  upstream: string | null;
  source_url: string;
  retrieved_at: string;
  latest: Point | null;
  series: Point[];
}

export interface SourceRef {
  id: string;
  name_en: string;
  name_ar: string;
  provider: string;
  license: string | null;
  terms_url: string | null;
  attribution_en: string | null;
  attribution_ar: string | null;
  reviewed_at: string | null;
}

export interface MarketContext {
  market: Market;
  indicators: IndicatorSeries[] | null;
  mapped_poi: { category: string; count: number; snapshot_at: string }[];
  sources: SourceRef[];
}

export interface SourceStatus extends SourceRef {
  status: string;
  allowed_audiences: string[];
  ai_processing_allowed: boolean;
  last_run_at: string | null;
  last_run_status: string | null;
}

const base = process.env.FURSA_API_URL ?? "http://localhost:8080";

export class ApiNotFound extends Error {}

async function get<T>(path: string): Promise<T> {
  const res = await fetch(`${base}/api/v1${path}`, {
    headers: { Accept: "application/json" },
    signal: AbortSignal.timeout(10_000),
  });
  if (res.status === 404) throw new ApiNotFound(path);
  if (!res.ok) throw new Error(`API ${path} returned ${res.status}`);
  return (await res.json()) as T;
}

export const getCoverage = () => get<Coverage>("/coverage");
export const getMarketContext = (country: string) =>
  get<MarketContext>(`/markets/${encodeURIComponent(country)}/context`);
export const getSources = () => get<{ sources: SourceStatus[] }>("/sources");

export interface PlanInfo {
  code: string; name_en: string; name_ar: string; price_usd_cents: number;
  active_projects: number; assessments_per_period: number; seats: number; full_library: boolean; idea_batches_per_period: number;
}

export const getPlans = () => get<{ plans: PlanInfo[]; payments_enabled: boolean }>("/plans");
