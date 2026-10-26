import type { Locale } from "@/i18n/config";
import type { IndicatorSeries } from "./api";

// Western digits in both locales keep figures comparable with cited sources;
// revisit with the native-review pass (docs/product/LOCALIZATION.md).
function numberLocale(locale: Locale) {
  return locale === "ar" ? "ar-u-nu-latn" : "en-US";
}

export function formatValue(raw: string | null, unit: IndicatorSeries["unit"], locale: Locale): string | null {
  if (raw === null) return null;
  const n = Number(raw);
  if (!Number.isFinite(n)) return null;
  const nl = numberLocale(locale);
  switch (unit) {
    case "usd":
      return new Intl.NumberFormat(nl, {
        // "US$" flips to "$US" inside Arabic text; the currency name does not.
        style: "currency", currency: "USD", currencyDisplay: locale === "ar" ? "name" : "symbol", notation: Math.abs(n) >= 1e6 ? "compact" : "standard", maximumFractionDigits: Math.abs(n) >= 1e6 ? 1 : 0,
      }).format(n);
    case "percent":
      return new Intl.NumberFormat(nl, { style: "percent", maximumFractionDigits: 1 }).format(n / 100);
    case "people":
      return new Intl.NumberFormat(nl, { notation: n >= 1e6 ? "compact" : "standard", maximumFractionDigits: 1 }).format(n);
    case "per_100_people":
    case "count":
      return new Intl.NumberFormat(nl, { maximumFractionDigits: 1 }).format(n);
  }
}

export function formatCount(n: number, locale: Locale): string {
  return new Intl.NumberFormat(numberLocale(locale)).format(n);
}

export function formatDate(iso: string, locale: Locale): string {
  return new Intl.DateTimeFormat(locale === "ar" ? "ar-u-nu-latn" : "en-GB", {
    year: "numeric", month: "short", day: "numeric", timeZone: "UTC",
  }).format(new Date(iso));
}
