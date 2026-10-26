"use client";

import { useEffect, useRef, useState, useSyncExternalStore } from "react";
import { getAppDictionary } from "@/i18n/app-dictionary";
import { api, type DictationSession } from "@/lib/client-api";
import { Icon } from "@/components/icon";
import "./dictation.css";

type State = "idle" | "connecting" | "listening" | "stopping";

const noSubscribe = () => () => {};
const canRecord = () => !!navigator.mediaDevices?.getUserMedia && typeof MediaRecorder !== "undefined" && typeof WebSocket !== "undefined";

// Sets a form control's value the way typing would, so React's onInput and
// uncontrolled FormData both see the dictated text.
function writeValue(el: HTMLInputElement | HTMLTextAreaElement, value: string) {
  Object.getOwnPropertyDescriptor(Object.getPrototypeOf(el), "value")?.set?.call(el, value);
  el.dispatchEvent(new Event("input", { bubbles: true }));
}

function recorderOptions(): MediaRecorderOptions | undefined {
  const type = "audio/webm;codecs=opus";
  return MediaRecorder.isTypeSupported(type) ? { mimeType: type } : undefined;
}

// DictationButton streams microphone audio to Deepgram (Nova-3) and inserts
// the live transcript at the caret of the field with targetId. The Go API
// reserves minutes from the workspace allowance and hands out a token valid
// only for opening one connection; audio never passes through FURSA.
export function DictationButton({ targetId }: { targetId: string }) {
  const supported = useSyncExternalStore(noSubscribe, canRecord, () => false);
  const lang = useSyncExternalStore(noSubscribe, () => document.documentElement.lang, () => "en");
  const t = getAppDictionary(lang === "ar" ? "ar" : "en").dictation;
  const [state, setState] = useState<State>("idle");
  const [problem, setProblem] = useState<string | null>(null);
  const live = useRef<{ stop: () => void; teardown: () => void } | null>(null);

  useEffect(() => () => live.current?.teardown(), []);

  if (!supported) return null;

  const errorText: Record<string, string> = {
    DICTATION_QUOTA_EXHAUSTED: t.quota, EMAIL_NOT_VERIFIED: t.verify,
    PLAN_EXCLUDES_DICTATION: t.plan, DICTATION_UNAVAILABLE: t.unavailable,
  };

  async function start() {
    const el = document.getElementById(targetId) as HTMLInputElement | HTMLTextAreaElement | null;
    if (!el) return;
    setProblem(null);
    setState("connecting");

    // Ask for the microphone before reserving minutes, so a declined prompt costs nothing.
    let stream: MediaStream;
    try {
      stream = await navigator.mediaDevices.getUserMedia({ audio: { echoCancellation: true, noiseSuppression: true } });
    } catch (e) {
      setState("idle");
      setProblem((e as DOMException).name === "NotFoundError" ? t.noMic : t.blocked);
      return;
    }

    const r = await api<DictationSession>("/dictation/sessions", { method: "POST", body: { language: lang === "ar" ? "ar" : "en" } });
    if (!r.ok) {
      stream.getTracks().forEach((track) => track.stop());
      setState("idle");
      setProblem(errorText[r.error.code] ?? t.failed);
      return;
    }
    const session = r.data;

    const from = el.selectionStart ?? el.value.length;
    const before = el.value.slice(0, from);
    const after = el.value.slice(el.selectionEnd ?? from);
    const gap = before && !/\s$/.test(before) ? " " : "";
    const finals: string[] = [];
    let interim = "";
    const render = () => {
      let head = before + gap + [...finals, interim].filter(Boolean).join(" ");
      if (el.maxLength > 0) head = head.slice(0, Math.max(0, el.maxLength - after.length));
      writeValue(el, head + after);
      el.setSelectionRange(head.length, head.length);
    };

    const params = new URLSearchParams({
      model: session.model, language: session.language_code,
      interim_results: "true", smart_format: "true", punctuate: "true",
    });
    const ws = new WebSocket(`wss://api.deepgram.com/v1/listen?${params}`, ["bearer", session.token]);
    let recorder: MediaRecorder | null = null;
    let opened = false;
    let done = false;
    let limit: ReturnType<typeof setTimeout> | undefined;
    let drain: ReturnType<typeof setTimeout> | undefined;

    // teardown releases everything and settles the session exactly once.
    const teardown = () => {
      if (done) return;
      done = true;
      clearTimeout(limit);
      clearTimeout(drain);
      if (recorder && recorder.state !== "inactive") { recorder.onstop = null; recorder.stop(); }
      stream.getTracks().forEach((track) => track.stop());
      if (ws.readyState === WebSocket.OPEN || ws.readyState === WebSocket.CONNECTING) ws.close();
      void fetch(`/api/v1/dictation/sessions/${session.id}/finish`, { method: "POST", credentials: "same-origin", keepalive: true });
      live.current = null;
      setState("idle");
    };

    // stop flushes the last audio, asks Deepgram for its final results, and
    // lets the server close the stream; teardown runs from onclose.
    const stop = () => {
      if (!recorder || recorder.state === "inactive") return teardown();
      setState("stopping");
      recorder.stop();
      drain = setTimeout(teardown, 4000);
    };

    ws.onopen = () => {
      opened = true;
      recorder = new MediaRecorder(stream, recorderOptions());
      recorder.ondataavailable = (e) => { if (e.data.size > 0 && ws.readyState === WebSocket.OPEN) ws.send(e.data); };
      recorder.onstop = () => { if (ws.readyState === WebSocket.OPEN) ws.send(JSON.stringify({ type: "CloseStream" })); };
      recorder.start(250);
      limit = setTimeout(stop, session.max_seconds * 1000);
      setState("listening");
      el.focus();
    };
    ws.onmessage = (m) => {
      let msg: { type?: string; is_final?: boolean; channel?: { alternatives?: { transcript?: string }[] } };
      try { msg = JSON.parse(m.data as string); } catch { return; }
      if (msg.type !== "Results") return;
      const text = msg.channel?.alternatives?.[0]?.transcript?.trim() ?? "";
      if (msg.is_final) {
        if (text) finals.push(text);
        interim = "";
      } else {
        interim = text;
      }
      render();
    };
    ws.onclose = () => {
      if (!opened) setProblem(t.failed);
      teardown();
    };

    live.current = { stop, teardown };
  }

  const busy = state === "connecting" || state === "stopping";
  const label = state === "connecting" ? t.connecting : state === "listening" ? t.listening : state === "stopping" ? t.stopping : t.start;
  return (
    <span className="dictate-wrap">
      <button type="button" className="dictate" aria-pressed={state === "listening"} aria-busy={busy || undefined} disabled={busy} title={t.note}
        onClick={() => (state === "listening" ? live.current?.stop() : start())}>
        {state === "listening" ? <span className="dictate-pulse" aria-hidden="true" /> : <Icon name="mic" />}
        <span>{label}</span>
      </button>
      {problem && <span role="status" className="dictate-problem">{problem}</span>}
    </span>
  );
}
