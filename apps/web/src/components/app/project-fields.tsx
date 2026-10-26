"use client";

import { useId, useState } from "react";
import { AE, LB, SA } from "country-flag-icons/react/3x2";
import type { AppDictionary } from "@/i18n/app-dictionary";
import type { Locale } from "@/i18n/config";
import { Icon } from "@/components/icon";
import { DictationButton } from "./dictation";
import "./new-project.css";

export const countries = [
  { code: "LB", Flag: LB, en: "Lebanon", ar: "لبنان" },
  { code: "SA", Flag: SA, en: "Saudi Arabia", ar: "السعودية" },
  { code: "AE", Flag: AE, en: "UAE", ar: "الإمارات" },
];

export function countryOf(code: string) {
  return countries.find((c) => c.code === code);
}

const IDEA_MIN = 50;
const IDEA_MAX = 2000;

// ProjectFields is the idea / buyer / country trio shared by the new-project
// form and the project overview's edit mode. Field names match both handlers.
export function ProjectFields({ t, locale, bad, idea = "", buyer = "", country = "LB" }: {
  t: AppDictionary; locale: Locale; bad?: string; idea?: string; buyer?: string; country?: string;
}) {
  const id = useId();
  const [ideaLength, setIdeaLength] = useState(idea.length);
  const n = new Intl.NumberFormat(locale);
  const ideaState = ideaLength === 0 ? "" : ideaLength < IDEA_MIN ? "short" : "ok";
  return (
    <>
      <div className={"np-field" + (bad === "idea" ? " field-error" : "")}>
        <div className="np-label-row">
          <label htmlFor={id + "-idea"}><span className="np-step">1</span>{t.project.idea}</label>
          <span className="np-label-tools">
            <span className="np-count" data-state={ideaState} aria-live="polite"><bdi>{n.format(ideaLength)} / {n.format(IDEA_MAX)}</bdi></span>
            <DictationButton targetId={id + "-idea"} />
          </span>
        </div>
        <textarea id={id + "-idea"} name="idea" className="np-input np-textarea" required minLength={IDEA_MIN} maxLength={IDEA_MAX} rows={6}
          defaultValue={idea} placeholder={t.project.ideaPlaceholder} aria-describedby={id + "-idea-hint"} aria-invalid={bad === "idea" || undefined}
          onInput={(e) => setIdeaLength(e.currentTarget.value.length)} />
        <p id={id + "-idea-hint"} className="np-hint">{t.project.ideaHint}</p>
      </div>

      <div className={"np-field" + (bad === "buyer_segment" ? " field-error" : "")}>
        <label htmlFor={id + "-buyer"}><span className="np-step">2</span>{t.project.buyer}</label>
        <div className="np-input-icon">
          <Icon name="users" />
          <input id={id + "-buyer"} name="buyer" className="np-input" required maxLength={300} defaultValue={buyer} placeholder={t.project.buyerPlaceholder}
            aria-describedby={id + "-buyer-hint"} aria-invalid={bad === "buyer_segment" || undefined} />
        </div>
        <p id={id + "-buyer-hint"} className="np-hint">{t.project.buyerHint}</p>
      </div>

      <fieldset className={"np-field" + (bad === "country_code" ? " field-error" : "")}>
        <legend><span className="np-step">3</span>{t.project.country}</legend>
        <div className="np-countries">
          {countries.map(({ code, Flag, en, ar }) => (
            <label key={code} className="np-country">
              <input type="radio" name="country" value={code} defaultChecked={code === country} />
              <Flag className="np-flag" aria-hidden="true" />
              <span>{locale === "ar" ? ar : en}</span>
              <Icon name="checkCircle" weight="fill" className="np-tick" />
            </label>
          ))}
        </div>
      </fieldset>
    </>
  );
}
