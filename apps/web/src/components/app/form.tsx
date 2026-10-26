"use client";

import { useId, type InputHTMLAttributes, type ReactNode, type SelectHTMLAttributes, type TextareaHTMLAttributes } from "react";
import type { ApiError } from "@/lib/client-api";
import type { AppDictionary } from "@/i18n/app-dictionary";
import { DictationButton } from "./dictation";

export function Field({ label, hint, error, dictate, children }: { label: string; hint?: string; error?: boolean; dictate?: boolean; children: (id: string, describedBy?: string) => ReactNode }) {
  const id = useId();
  const hintId = hint ? id + "-hint" : undefined;
  return (
    <div className={"field" + (error ? " field-error" : "")}>
      {dictate ? <div className="field-head"><label htmlFor={id}>{label}</label><DictationButton targetId={id} /></div> : <label htmlFor={id}>{label}</label>}
      {children(id, hintId)}
      {hint && <p id={hintId} className="field-hint">{hint}</p>}
    </div>
  );
}

export function TextInput({ label, hint, error, ...props }: InputHTMLAttributes<HTMLInputElement> & { label: string; hint?: string; error?: boolean }) {
  return <Field label={label} hint={hint} error={error}>{(id, d) => <input id={id} aria-describedby={d} aria-invalid={error || undefined} className="input" {...props} />}</Field>;
}

export function TextArea({ label, hint, error, dictate = true, ...props }: TextareaHTMLAttributes<HTMLTextAreaElement> & { label: string; hint?: string; error?: boolean; dictate?: boolean }) {
  return <Field label={label} hint={hint} error={error} dictate={dictate && !props.disabled && !props.readOnly}>{(id, d) => <textarea id={id} aria-describedby={d} aria-invalid={error || undefined} className="input textarea" {...props} />}</Field>;
}

export function Select({ label, options, error, ...props }: SelectHTMLAttributes<HTMLSelectElement> & { label: string; options: [string, string][]; error?: boolean }) {
  return (
    <Field label={label} error={error}>
      {(id) => (
        <select id={id} className="input" aria-invalid={error || undefined} {...props}>
          {options.map(([value, text]) => <option key={value} value={value}>{text}</option>)}
        </select>
      )}
    </Field>
  );
}

export function ErrorNote({ error, t }: { error: ApiError | null; t: AppDictionary }) {
  if (!error) return null;
  return <p role="alert" className="form-error">{t.errors[error.code] ?? t.errors.generic}</p>;
}

export function invalidField(error: ApiError | null): string | undefined {
  return error?.code === "INVALID_INPUT" ? (error.details?.field as string | undefined) : undefined;
}

// safeNext accepts only same-site paths, so a crafted ?next= cannot send a
// signed-in user to another site.
export function safeNext(next: string | null, locale: string): string {
  if (next && next.startsWith("/") && !next.startsWith("//") && !next.startsWith("/\\")) return next;
  return `/${locale}/app`;
}
