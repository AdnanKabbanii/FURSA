"use client";

import { useRouter } from "next/navigation";
import { useCallback, useEffect, useState, type FormEvent } from "react";
import { getAppDictionary } from "@/i18n/app-dictionary";
import { api, type ApiError } from "@/lib/client-api";
import { formatDate, UsageCard, useMe } from "./app-shell";
import { ErrorNote, TextInput } from "./form";

type SessionInfo = { id: string; created_at: string; last_seen_at: string; user_agent: string; current: boolean };
type Member = { user_id: string; email: string; role: string; joined_at: string };
type Invite = { id: string; email: string; expires_at: string };

export function Settings() {
  const { locale } = useMe();
  const t = getAppDictionary(locale);
  return (
    <div className="settings">
      <h1 className="section-title">{t.settings.title}</h1>
      <div className="app-grid">
        <div className="form-stack">
          <WorkspaceSection />
          <MembersSection />
          <h2 className="panel-label">{t.settings.account}</h2>
          <PasswordSection />
          <SessionsSection />
        </div>
        <UsageCard />
      </div>
    </div>
  );
}

function PasswordSection() {
  const { locale } = useMe();
  const t = getAppDictionary(locale);
  const [error, setError] = useState<ApiError | null>(null);
  const [done, setDone] = useState(false);
  const [busy, setBusy] = useState(false);

  async function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const form = e.currentTarget;
    const f = new FormData(form);
    setBusy(true);
    const r = await api("/auth/password/change", { method: "POST", body: { current_password: f.get("current"), new_password: f.get("next") } });
    setBusy(false);
    if (!r.ok) return setError(r.error);
    setError(null);
    setDone(true);
    form.reset();
  }

  return (
    <form className="panel form-stack" onSubmit={submit} noValidate>
      <h3 className="panel-label small">{t.settings.changePassword}</h3>
      <TextInput label={t.auth.currentPassword} name="current" type="password" autoComplete="current-password" required />
      <TextInput label={t.auth.newPassword} name="next" type="password" autoComplete="new-password" required minLength={10} hint={t.auth.passwordHint} />
      <ErrorNote error={error} t={t} />
      {done && <p role="status" className="success-note">{t.settings.passwordChanged}</p>}
      <button className="button button-primary" disabled={busy}>{t.project.save}</button>
    </form>
  );
}

function SessionsSection() {
  const { locale } = useMe();
  const t = getAppDictionary(locale);
  const router = useRouter();
  const [sessions, setSessions] = useState<SessionInfo[] | null>(null);
  const load = useCallback(async () => {
    const r = await api<{ sessions: SessionInfo[] }>("/auth/sessions");
    if (r.ok) setSessions(r.data.sessions);
  }, []);
  useEffect(() => {
    let alive = true;
    api<{ sessions: SessionInfo[] }>("/auth/sessions").then((r) => {
      if (alive && r.ok) setSessions(r.data.sessions);
    });
    return () => { alive = false; };
  }, []);

  async function revoke(s: SessionInfo) {
    await api(`/auth/sessions/${s.id}`, { method: "DELETE" });
    if (s.current) {
      router.replace(`/${locale}/login`);
      return;
    }
    await load();
  }

  async function revokeOthers() {
    await api("/auth/sessions/revoke-others", { method: "POST" });
    await load();
  }

  return (
    <div className="panel form-stack">
      <h3 className="panel-label small">{t.settings.sessions}</h3>
      {sessions === null ? <p className="loading-state">{t.app.loading}</p> : (
        <ul className="item-list">
          {sessions.map((s) => (
            <li key={s.id} className="item item-row">
              <span className="item-meta ua" dir="ltr">{shortUA(s.user_agent)}</span>
              {s.current && <span className="badge badge-positive">{t.settings.thisDevice}</span>}
              <span className="item-meta">{t.settings.lastActive}: <bdi>{formatDate(s.last_seen_at, locale, true)}</bdi></span>
              <button type="button" className="text-button" onClick={() => revoke(s)}>{t.settings.signOutDevice}</button>
            </li>
          ))}
        </ul>
      )}
      {sessions && sessions.length > 1 && <button type="button" className="button button-secondary" onClick={revokeOthers}>{t.settings.signOutOthers}</button>}
    </div>
  );
}

function shortUA(ua: string): string {
  if (!ua) return "—";
  const browser = /Edg\//.test(ua) ? "Edge" : /Chrome\//.test(ua) ? "Chrome" : /Firefox\//.test(ua) ? "Firefox" : /Safari\//.test(ua) ? "Safari" : "Browser";
  const os = /Windows/.test(ua) ? "Windows" : /Android/.test(ua) ? "Android" : /iPhone|iPad/.test(ua) ? "iOS" : /Mac OS/.test(ua) ? "macOS" : /Linux/.test(ua) ? "Linux" : "";
  return os ? `${browser} · ${os}` : browser;
}

function WorkspaceSection() {
  const { me, locale, reload } = useMe();
  const t = getAppDictionary(locale);
  const router = useRouter();

  async function switchTo(id: string) {
    const r = await api("/me/workspace", { method: "POST", body: { workspace_id: id } });
    if (r.ok) {
      await reload();
      router.push(`/${locale}/app`);
    }
  }

  return (
    <div className="panel form-stack">
      <h2 className="panel-label">{t.settings.workspaceTitle}</h2>
      <p className="field-hint">{t.settings.planNote}</p>
      {me.memberships.length > 1 && (
        <>
          <h3 className="panel-label small">{t.settings.yourWorkspaces}</h3>
          <ul className="item-list">
            {me.memberships.map((m) => (
              <li key={m.id} className="item item-row">
                <span>{m.name}</span>
                <span className="badge">{m.role === "owner" ? t.app.owner : t.app.member}</span>
                {m.id === me.workspace.id ? <span className="badge badge-positive">{t.settings.current}</span>
                  : <button type="button" className="text-button" onClick={() => switchTo(m.id)}>{t.settings.switchTo}</button>}
              </li>
            ))}
          </ul>
        </>
      )}
    </div>
  );
}

function MembersSection() {
  const { me, locale, reload } = useMe();
  const t = getAppDictionary(locale);
  const router = useRouter();
  const [members, setMembers] = useState<Member[] | null>(null);
  const [invites, setInvites] = useState<Invite[]>([]);
  const [error, setError] = useState<ApiError | null>(null);
  const [sent, setSent] = useState(false);
  const isOwner = me.workspace.role === "owner";

  const load = useCallback(async () => {
    const r = await api<{ members: Member[]; invites: Invite[] }>("/workspace/members");
    if (r.ok) {
      setMembers(r.data.members);
      setInvites(r.data.invites ?? []);
    }
  }, []);
  useEffect(() => {
    let alive = true;
    api<{ members: Member[]; invites: Invite[] }>("/workspace/members").then((r) => {
      if (alive && r.ok) {
        setMembers(r.data.members);
        setInvites(r.data.invites ?? []);
      }
    });
    return () => { alive = false; };
  }, [me.workspace.id]);

  async function invite(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    const form = e.currentTarget;
    const f = new FormData(form);
    const r = await api("/workspace/invites", { method: "POST", body: { email: f.get("email") } });
    if (!r.ok) return setError(r.error);
    setError(null);
    setSent(true);
    form.reset();
    await Promise.all([load(), reload()]);
  }

  async function revokeInvite(id: string) {
    await api(`/workspace/invites/${id}`, { method: "DELETE" });
    await Promise.all([load(), reload()]);
  }

  async function remove(m: Member) {
    const r = await api(`/workspace/members/${m.user_id}`, { method: "DELETE" });
    if (!r.ok) return setError(r.error);
    if (m.user_id === me.user.id) {
      await reload();
      router.push(`/${locale}/app`);
      return;
    }
    await Promise.all([load(), reload()]);
  }

  return (
    <div className="panel form-stack">
      <h3 className="panel-label small">{t.settings.members} <bdi>({me.usage.seats_used}/{me.usage.seats_limit})</bdi></h3>
      {members === null ? <p className="loading-state">{t.app.loading}</p> : (
        <ul className="item-list">
          {members.map((m) => (
            <li key={m.user_id} className="item item-row">
              <span dir="ltr">{m.email}</span>
              <span className="badge">{m.role === "owner" ? t.app.owner : t.app.member}</span>
              {m.role !== "owner" && (isOwner || m.user_id === me.user.id) && (
                <button type="button" className="text-button" onClick={() => remove(m)}>{m.user_id === me.user.id ? t.settings.leave : t.settings.remove}</button>
              )}
            </li>
          ))}
        </ul>
      )}
      {isOwner && invites.length > 0 && (
        <>
          <h3 className="panel-label small">{t.settings.pending}</h3>
          <ul className="item-list">
            {invites.map((i) => (
              <li key={i.id} className="item item-row">
                <span dir="ltr">{i.email}</span>
                <span className="item-meta"><bdi>{formatDate(i.expires_at, locale)}</bdi></span>
                <button type="button" className="text-button" onClick={() => revokeInvite(i.id)}>{t.settings.revoke}</button>
              </li>
            ))}
          </ul>
        </>
      )}
      {isOwner && (
        <form className="form-stack" onSubmit={invite} noValidate>
          <TextInput label={t.settings.invite} name="email" type="email" dir="ltr" required />
          <ErrorNote error={error} t={t} />
          {sent && <p role="status" className="success-note">{t.settings.inviteSent}</p>}
          <button className="button button-secondary">{t.settings.invite}</button>
        </form>
      )}
    </div>
  );
}
