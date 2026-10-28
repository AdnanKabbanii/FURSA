"use client";

// Browser calls go to the same-origin /api/v1 path, which next.config.ts
// rewrites to the Go API. The session cookie is HttpOnly and first-party, so
// scripts never see it; authorization always happens in Go.

export type ApiError = { code: string; details?: Record<string, unknown>; status: number };

export type ApiResult<T> = { ok: true; status: number; data: T } | { ok: false; status: number; error: ApiError };

type Options = { method?: string; body?: unknown; idempotencyKey?: string };

export async function api<T = unknown>(path: string, opts: Options = {}): Promise<ApiResult<T>> {
  const headers: Record<string, string> = { Accept: "application/json" };
  if (opts.body !== undefined) headers["Content-Type"] = "application/json";
  if (opts.idempotencyKey) headers["Idempotency-Key"] = opts.idempotencyKey;
  let res: Response;
  try {
    res = await fetch(`/api/v1${path}`, {
      method: opts.method ?? "GET",
      headers,
      body: opts.body === undefined ? undefined : JSON.stringify(opts.body),
      credentials: "same-origin",
      cache: "no-store",
    });
  } catch {
    return { ok: false, status: 0, error: { code: "network", status: 0 } };
  }
  const text = await res.text();
  const json = text ? safeParse(text) : null;
  if (res.ok) return { ok: true, status: res.status, data: json as T };
  const err = (json as { error?: { code?: string; details?: Record<string, unknown> } } | null)?.error;
  return { ok: false, status: res.status, error: { code: err?.code ?? "generic", details: err?.details, status: res.status } };
}

function safeParse(text: string): unknown {
  try {
    return JSON.parse(text);
  } catch {
    return null;
  }
}

export function newIdempotencyKey(): string {
  return crypto.randomUUID();
}

// Shapes from services/api (internal/workspace, internal/auth).
export type DictationSession = { id: string; token: string; expires_in: number; max_seconds: number; model: string; language_code: string };

export type Plan = {
  code: string; name_en: string; name_ar: string; price_usd_cents: number;
  active_projects: number; assessments_per_period: number; seats: number; full_library: boolean; idea_batches_per_period: number;
  dictation_seconds_per_period: number;
};

export type Me = {
  user: { id: string; email: string; email_verified: boolean; locale: "ar" | "en" };
  workspace: { id: string; role: "owner" | "member" };
  plan: Plan;
  usage: {
    active_projects: number; active_projects_limit: number; assessments_limit: number;
    assessments_committed: number; assessments_reserved: number; period_start: string | null; period_end: string | null;
    seats_used: number; seats_limit: number;
    idea_batches_limit: number; idea_batches_used: number; idea_period_end: string | null;
    dictation_seconds_limit: number; dictation_seconds_used: number;
  };
  memberships: { id: string; name: string; role: string; plan: string }[];
};

export type Project = {
  id: string; idea: string; buyer_segment: string; country_code: string; status: "active" | "archived";
  created_at: string; updated_at: string; archived_at: string | null; version: number;
};

export type Evidence = { id: string; source_type: string; observed_on: string; country_code: string; business_label: string | null; summary: string; created_at: string };
export type Assumption = { id: string; statement: string; risk: string; status: string; created_at: string; updated_at: string };
export type Experiment = {
  id: string; hypothesis: string; method: string; success_threshold: string; starts_on: string | null; ends_on: string | null;
  status: string; result_summary: string | null; limitations: string | null; created_at: string; updated_at: string;
  assumption_id?: string | null; steps?: { text: string; done: boolean }[];
  target_successes?: number | null; target_contacts?: number | null; first_message?: string | null;
};
export type Decision = { id: string; decision: string; rationale: string; next_review_on: string | null; decided_at: string };

// Two-week test loop.
export type ContactStage = "contacted" | "replied" | "interested" | "paid" | "declined";
export type TestContact = { id: string; label: string; channel: string | null; stage: ContactStage; notes: number; updated_at: string };
export type TestNote = { id: string; summary: string; contact_id: string | null; created_at: string };
export type TestProject = { id: string; title: string; buyer_segment: string; country_code: string };
export type TestView = {
  experiment: Experiment; project: TestProject; assumption: string | null; contacts: TestContact[]; notes: TestNote[];
  stages: Partial<Record<ContactStage, number>>; day: number; days: number; decision: Decision | null;
};
export type TestSummary = {
  experiment_id: string; project: TestProject; day: number; days: number; ends_on: string | null; next_step: string | null;
  steps_done: number; steps_total: number; stages: Partial<Record<ContactStage, number>>; contacts: number;
  target_successes: number | null; target_contacts: number | null; success_threshold: string;
};
export type Today = { tests: TestSummary[]; week: { contacts_added: number; notes_logged: number; decisions: number } };
export type Job = { id: string; project_id: string; state: "queued" | "running" | "completed" | "failed" | "cancelled"; created_at: string; finished_at: string | null; error: string | null; assessment_id: string | null };
export type AssessmentSummary = { id: string; job_id: string; status: string; evidence_status: string | null; review_status: string; created_at: string };

export type FounderProfile = {
  country_code: string; budget_band: string | null; skills: string[]; weekly_hours: number | null; goal: string | null; interests: string | null;
};

export type ContextFact = { id: string; label_en: string; label_ar: string; value: string; unit: string; period: string; source_id: string; source_name: string };

export type Starter = {
  title_ar: string; title_en: string; buyer_ar: string; buyer_en: string; problem_ar: string; problem_en: string; fit_ar: string; fit_en: string;
  context_fact_ids: string[]; unknowns_ar: string[]; unknowns_en: string[];
  riskiest_assumption_ar: string; riskiest_assumption_en: string; first_test_ar: string; first_test_en: string;
  success_threshold_ar: string; success_threshold_en: string;
  // Workbench detail; absent on batches made before it existed.
  steps_ar?: string[]; steps_en?: string[]; channels_ar?: string[]; channels_en?: string[];
  first_message_ar?: string; first_message_en?: string; alternatives_ar?: string[]; alternatives_en?: string[];
};

export type IdeaDraft = { title_en: string; title_ar: string; state: "checking" | "passed" | "dropped" };

// Live view of a running batch; only approved, public material.
export type IdeaProgress = {
  stage: "reading" | "drafting" | "checking" | "repairing" | "finishing";
  country: string;
  sources: { id: string; name_en: string; name_ar: string; facts: number }[];
  fact_count: number;
  sample_facts: ContextFact[];
  drafts: IdeaDraft[];
  models: { role: "writer" | "checker"; key: string; provider: string }[];
};

export type IdeaBatch = {
  id: string; status: "running" | "completed" | "failed"; created_at: string; profile: FounderProfile;
  result: {
    label: string; starters: Starter[]; facts: ContextFact[]; removed_count: number;
    reviews?: { model: string; reason: string }[];
    engine?: { writer: string; checker: string; prompt_version: string };
  } | null;
  progress: IdeaProgress | null;
};
