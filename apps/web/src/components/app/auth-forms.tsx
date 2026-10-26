"use client";

import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { useEffect, useRef, useState, type FormEvent } from "react";
import type { Locale } from "@/i18n/config";
import { getAppDictionary } from "@/i18n/app-dictionary";
import { api, type ApiError } from "@/lib/client-api";
import { ErrorNote, TextInput, safeNext } from "./form";

function useSubmit() {
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<ApiError | null>(null);
  return { busy, setBusy, error, setError };
}

export function LoginForm({ locale }: { locale: Locale }) {
  const t = getAppDictionary(locale);
  const router = useRouter();
  const next = useSearchParams().get("next");
  const { busy, setBusy, error, setError } = useSubmit();

  async function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const f = new FormData(e.currentTarget);
    setBusy(true);
    const res = await api("/auth/login", { method: "POST", body: { email: f.get("email"), password: f.get("password") } });
    setBusy(false);
    if (!res.ok) return setError(res.error);
    router.replace(safeNext(next, locale));
    router.refresh();
  }

  return (
    <form className="auth-card" onSubmit={submit} noValidate>
      <h1>{t.auth.loginTitle}</h1>
      <TextInput label={t.auth.email} name="email" type="email" autoComplete="email" required dir="ltr" />
      <TextInput label={t.auth.password} name="password" type="password" autoComplete="current-password" required />
      <ErrorNote error={error} t={t} />
      <button className="button button-primary button-block" disabled={busy}>{busy ? t.auth.working : t.auth.login}</button>
      <p className="auth-links">
        <Link href={`/${locale}/forgot-password`}>{t.auth.forgot}</Link>
      </p>
      <p className="auth-links">{t.auth.noAccount} <Link href={`/${locale}/signup${next ? `?next=${encodeURIComponent(next)}` : ""}`}>{t.auth.signup}</Link></p>
    </form>
  );
}

export function SignupForm({ locale }: { locale: Locale }) {
  const t = getAppDictionary(locale);
  const router = useRouter();
  const next = useSearchParams().get("next");
  const { busy, setBusy, error, setError } = useSubmit();
  const [checkEmail, setCheckEmail] = useState(false);

  async function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const f = new FormData(e.currentTarget);
    setBusy(true);
    const res = await api<{ authenticated: boolean }>("/auth/signup", { method: "POST", body: { email: f.get("email"), password: f.get("password"), locale } });
    setBusy(false);
    if (!res.ok) return setError(res.error);
    if (!res.data.authenticated) return setCheckEmail(true);
    router.replace(safeNext(next, locale));
    router.refresh();
  }

  if (checkEmail) {
    return (
      <div className="auth-card" role="status">
        <h1>{t.auth.checkEmail}</h1>
        <p className="auth-lead">{t.auth.checkEmailLead}</p>
        <Link className="button button-secondary button-block" href={`/${locale}/login`}>{t.auth.login}</Link>
      </div>
    );
  }
  return (
    <form className="auth-card" onSubmit={submit} noValidate>
      <h1>{t.auth.signupTitle}</h1>
      <p className="auth-lead">{t.auth.signupLead}</p>
      <TextInput label={t.auth.email} name="email" type="email" autoComplete="email" required dir="ltr" error={error?.code === "INVALID_EMAIL"} />
      <TextInput label={t.auth.password} name="password" type="password" autoComplete="new-password" required minLength={10} maxLength={128}
        hint={t.auth.passwordHint} error={error?.code === "WEAK_PASSWORD"} />
      <ErrorNote error={error} t={t} />
      <button className="button button-primary button-block" disabled={busy}>{busy ? t.auth.working : t.auth.signup}</button>
      <p className="auth-links">{t.auth.haveAccount} <Link href={`/${locale}/login${next ? `?next=${encodeURIComponent(next)}` : ""}`}>{t.auth.login}</Link></p>
    </form>
  );
}

export function ForgotForm({ locale }: { locale: Locale }) {
  const t = getAppDictionary(locale);
  const { busy, setBusy, error, setError } = useSubmit();
  const [sent, setSent] = useState(false);

  async function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const f = new FormData(e.currentTarget);
    setBusy(true);
    const res = await api("/auth/password/forgot", { method: "POST", body: { email: f.get("email") } });
    setBusy(false);
    if (!res.ok) return setError(res.error);
    setSent(true);
  }

  return (
    <form className="auth-card" onSubmit={submit} noValidate>
      <h1>{t.auth.forgotTitle}</h1>
      {sent ? <p role="status" className="auth-lead">{t.auth.forgotSent}</p> : (
        <>
          <p className="auth-lead">{t.auth.forgotLead}</p>
          <TextInput label={t.auth.email} name="email" type="email" autoComplete="email" required dir="ltr" />
          <ErrorNote error={error} t={t} />
          <button className="button button-primary button-block" disabled={busy}>{busy ? t.auth.working : t.auth.sendLink}</button>
        </>
      )}
      <p className="auth-links"><Link href={`/${locale}/login`}>{t.auth.login}</Link></p>
    </form>
  );
}

export function ResetForm({ locale }: { locale: Locale }) {
  const t = getAppDictionary(locale);
  const router = useRouter();
  const token = useSearchParams().get("token");
  const { busy, setBusy, error, setError } = useSubmit();

  async function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const f = new FormData(e.currentTarget);
    setBusy(true);
    const res = await api("/auth/password/reset", { method: "POST", body: { token, password: f.get("password") } });
    setBusy(false);
    if (!res.ok) return setError(res.error);
    router.replace(`/${locale}/app`);
    router.refresh();
  }

  if (!token) return <div className="auth-card"><p role="alert" className="form-error">{t.auth.missingToken}</p></div>;
  return (
    <form className="auth-card" onSubmit={submit} noValidate>
      <h1>{t.auth.resetTitle}</h1>
      <p className="auth-lead">{t.auth.resetLead}</p>
      <TextInput label={t.auth.newPassword} name="password" type="password" autoComplete="new-password" required minLength={10} maxLength={128} hint={t.auth.passwordHint} />
      <ErrorNote error={error} t={t} />
      <button className="button button-primary button-block" disabled={busy}>{busy ? t.auth.working : t.auth.savePassword}</button>
      {error?.code === "INVALID_TOKEN" && <p className="auth-links"><Link href={`/${locale}/forgot-password`}>{t.auth.forgot}</Link></p>}
    </form>
  );
}

// Verification needs a deliberate click: some email scanners open links
// automatically, and a GET must never change state.
export function VerifyEmail({ locale }: { locale: Locale }) {
  const t = getAppDictionary(locale);
  const token = useSearchParams().get("token");
  const { busy, setBusy, error, setError } = useSubmit();
  const [done, setDone] = useState(false);
  const button = useRef<HTMLButtonElement>(null);
  useEffect(() => button.current?.focus(), []);

  async function confirm() {
    setBusy(true);
    const res = await api("/auth/verify-email", { method: "POST", body: { token } });
    setBusy(false);
    if (!res.ok) return setError(res.error);
    setDone(true);
  }

  if (!token) return <div className="auth-card"><p role="alert" className="form-error">{t.auth.missingToken}</p></div>;
  return (
    <div className="auth-card">
      <h1>{done ? t.auth.verified : t.auth.verifyTitle}</h1>
      <ErrorNote error={error} t={t} />
      {done
        ? <Link className="button button-primary button-block" href={`/${locale}/app`}>{t.auth.continue}</Link>
        : <button ref={button} className="button button-primary button-block" onClick={confirm} disabled={busy}>{busy ? t.auth.working : t.auth.continue}</button>}
    </div>
  );
}

export function AcceptInvite({ locale }: { locale: Locale }) {
  const t = getAppDictionary(locale);
  const router = useRouter();
  const token = useSearchParams().get("token");
  const { busy, setBusy, error, setError } = useSubmit();

  async function accept() {
    setBusy(true);
    const res = await api("/invites/accept", { method: "POST", body: { token } });
    setBusy(false);
    if (!res.ok) return setError(res.error);
    router.replace(`/${locale}/app`);
    router.refresh();
  }

  if (!token) return <div className="auth-card"><p role="alert" className="form-error">{t.auth.missingToken}</p></div>;
  const next = encodeURIComponent(`/${locale}/invite?token=${token}`);
  return (
    <div className="auth-card">
      <h1>{t.auth.inviteTitle}</h1>
      <p className="auth-lead">{t.auth.inviteLead}</p>
      <ErrorNote error={error} t={t} />
      <button className="button button-primary button-block" onClick={accept} disabled={busy}>{busy ? t.auth.working : t.auth.accept}</button>
      {error?.code === "UNAUTHENTICATED" && (
        <p className="auth-links">{t.auth.signInToAccept}{" "}
          <Link href={`/${locale}/login?next=${next}`}>{t.auth.login}</Link> · <Link href={`/${locale}/signup?next=${next}`}>{t.auth.signup}</Link>
        </p>
      )}
    </div>
  );
}
