"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { getAppDictionary } from "@/i18n/app-dictionary";
import { api, type Today } from "@/lib/client-api";
import { Icon } from "@/components/icon";
import { useMe } from "./app-shell";
import "./today-panel.css";

const fill = (s: string, vars: Record<string, string | number>) => s.replace(/\{(\w+)\}/g, (_, k) => String(vars[k] ?? ""));

// The home for a founder with running tests: each test's day, target
// progress and next step, plus this week's real actions. Renders nothing
// when no test is running.
export function TodayPanel({ onLoaded }: { onLoaded?: (hasTests: boolean) => void }) {
  const { locale, me } = useMe();
  const t = getAppDictionary(locale);
  const [today, setToday] = useState<Today | null>(null);

  useEffect(() => {
    let alive = true;
    api<Today>("/today").then((r) => {
      if (!alive || !r.ok) return;
      setToday(r.data);
      onLoaded?.(r.data.tests.length > 0);
    });
    return () => { alive = false; };
    // onLoaded is a stable setter from the parent.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [me.workspace.id]);

  if (!today || today.tests.length === 0) return null;
  const T = t.today;
  const S = t.test;
  return (
    <section className="today" aria-labelledby="today-title">
      <header className="today-head">
        <div>
          <h1 id="today-title">{T.title}</h1>
          <p>{T.lead}</p>
        </div>
        <ul className="today-week" aria-label={T.week}>
          <li><bdi>{fill(T.contacts, { n: today.week.contacts_added })}</bdi></li>
          <li><bdi>{fill(T.notes, { n: today.week.notes_logged })}</bdi></li>
          <li><bdi>{fill(T.decisions, { n: today.week.decisions })}</bdi></li>
        </ul>
      </header>
      <ul className="today-tests">
        {today.tests.map((x) => {
          const paid = x.stages.paid ?? 0;
          const k = x.target_successes ?? 0;
          const over = x.day > x.days;
          return (
            <li key={x.experiment_id}>
              <Link className="today-test" href={`/${locale}/app/test?id=${x.experiment_id}`}>
                <span className="today-day" data-over={over || undefined}>
                  <strong><bdi>{Math.min(x.day, x.days)}</bdi></strong>
                  <small>/ <bdi>{x.days}</bdi></small>
                </span>
                <span className="today-body">
                  <span className="today-title" dir="auto">{x.project.title}</span>
                  <span className="today-next"><em>{T.next}</em><bdi dir="auto">{x.next_step ?? T.allSteps}</bdi></span>
                  <span className="today-progress">
                    {k > 0 ? <bdi>{fill(S.paidOf, { paid, k })}</bdi> : <span>{x.success_threshold}</span>}
                    {x.target_contacts ? <bdi>{fill(S.contactedOf, { c: x.contacts, n: x.target_contacts })}</bdi> : null}
                    {over && <span className="today-decide">{S.decideNow}</span>}
                  </span>
                </span>
                <span className="today-open">{T.open}<Icon name="arrow" className="directional-icon" /></span>
              </Link>
            </li>
          );
        })}
      </ul>
      <p className="today-more"><Link className="text-link" href={`/${locale}/app/discover`}>{T.another}</Link></p>
    </section>
  );
}
