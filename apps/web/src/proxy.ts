import { NextResponse, type NextRequest } from "next/server";
import { isLocale, localeFromAcceptLanguage } from "@/i18n/config";

// Send visitors without a session cookie straight to sign-in instead of
// flashing the app shell. This only checks that a cookie exists; the Go API
// validates the session on every request.
const sessionCookies = ["__Host-fursa_session", "fursa_session"];

// The interface language a visitor last used. It is a display preference only,
// never an inference about where they live (docs/product/LOCALIZATION.md).
const localeCookie = "fursa_locale";
const oneYear = 60 * 60 * 24 * 365;

export function proxy(request: NextRequest) {
  const { pathname } = request.nextUrl;
  const saved = request.cookies.get(localeCookie)?.value;

  // The bare domain opens in the visitor's language: their last choice on
  // this site, otherwise their device language.
  if (pathname === "/") {
    const locale = saved && isLocale(saved) ? saved : localeFromAcceptLanguage(request.headers.get("accept-language"));
    const url = request.nextUrl.clone();
    url.pathname = "/" + locale;
    const res = NextResponse.redirect(url, 307);
    res.headers.set("Vary", "Accept-Language, Cookie");
    res.headers.set("Cache-Control", "private, no-store");
    return res;
  }

  const [, locale] = pathname.split("/");
  const inApp = pathname === `/${locale}/app` || pathname.startsWith(`/${locale}/app/`);
  let res: NextResponse;
  if (inApp && !sessionCookies.some((name) => request.cookies.has(name))) {
    const url = request.nextUrl.clone();
    url.pathname = `/${locale}/login`;
    url.search = `?next=${encodeURIComponent(pathname)}`;
    res = NextResponse.redirect(url);
  } else {
    res = NextResponse.next();
  }
  // Remember the language the visitor is reading, so "/" reopens it. Link
  // prefetches (for example the language switcher) are not a visit and must
  // not change it.
  const prefetch = request.headers.has("next-router-prefetch") || request.headers.get("purpose") === "prefetch" || request.headers.get("sec-purpose")?.includes("prefetch");
  if (isLocale(locale) && saved !== locale && !prefetch) {
    res.cookies.set(localeCookie, locale, { path: "/", maxAge: oneYear, sameSite: "lax", httpOnly: true, secure: request.nextUrl.protocol === "https:" });
  }
  return res;
}

export const config = {
  matcher: ["/", "/ar", "/en", "/ar/:path*", "/en/:path*"],
};
