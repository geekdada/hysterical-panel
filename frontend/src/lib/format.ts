import * as m from "~/paraglide/messages.js";
import { intlLocale } from "~/lib/locale";

// Shared formatting helpers. Bytes use binary units; relative time is the live
// "Ns ago" readout used across the panel. All durations are clamped at zero so
// clock skew never renders a negative age.

const BYTE_UNITS = ["B", "KiB", "MiB", "GiB", "TiB", "PiB"] as const;
const numberFormatters = new Map<string, Intl.NumberFormat>();
const dateTimeFormatters = new Map<string, Intl.DateTimeFormat>();

function getNumberFormatter(locale: string, fractionDigits?: number): Intl.NumberFormat {
  const key = fractionDigits === undefined ? locale : `${locale}|${fractionDigits}`;
  let formatter = numberFormatters.get(key);
  if (!formatter) {
    formatter = new Intl.NumberFormat(
      locale,
      fractionDigits === undefined
        ? undefined
        : { maximumFractionDigits: fractionDigits, minimumFractionDigits: fractionDigits }
    );
    numberFormatters.set(key, formatter);
  }
  return formatter;
}

function getDateTimeFormatter(locale: string, tz?: string): Intl.DateTimeFormat {
  const key = `${locale}|${tz ?? ""}`;
  let formatter = dateTimeFormatters.get(key);
  if (!formatter) {
    formatter = new Intl.DateTimeFormat(locale, {
      dateStyle: undefined,
      year: "numeric",
      month: "numeric",
      day: "numeric",
      hour: "numeric",
      minute: "2-digit",
      second: "2-digit",
      ...(tz ? { timeZone: tz } : undefined),
    });
    dateTimeFormatters.set(key, formatter);
  }
  return formatter;
}

export type FormattedByteParts = {
  value: string;
  unit: string;
};

export function formatBytesParts(bytes: number, locale = intlLocale()): FormattedByteParts {
  const safe = Math.max(0, bytes);
  if (safe < 1) return { value: "0", unit: BYTE_UNITS[0] };
  const i = Math.min(Math.floor(Math.log(safe) / Math.log(1024)), BYTE_UNITS.length - 1);
  const val = safe / 1024 ** i;
  return {
    value: getNumberFormatter(locale, i === 0 ? 0 : 1).format(val),
    unit: BYTE_UNITS[i] ?? BYTE_UNITS[0],
  };
}

export function formatBytesPerSecondParts(
  bytesPerSecond: number,
  locale = intlLocale()
): FormattedByteParts {
  const { value, unit } = formatBytesParts(bytesPerSecond, locale);
  return { value, unit: `${unit}/s` };
}

export function formatBytes(bytes: number, locale = intlLocale()): string {
  if (bytes === 0) return m.format_bytes_zero();
  const { value, unit } = formatBytesParts(bytes, locale);
  return `${value} ${unit}`;
}

export function formatBytesPerSecond(bytesPerSecond: number, locale = intlLocale()): string {
  return `${formatBytes(Math.max(0, bytesPerSecond), locale)}/s`;
}

export function relTime(fromMs: number, nowMs: number | null): string {
  if (nowMs === null) return m.common_em_dash();
  const s = Math.max(0, Math.round((nowMs - fromMs) / 1000));
  if (s < 5) return m.format_just_now();
  if (s < 60) return m.format_seconds_ago({ s: String(s) });
  const mins = Math.floor(s / 60);
  if (mins < 60) return m.format_minutes_ago({ m: String(mins) });
  const hours = Math.floor(mins / 60);
  if (hours < 24) return m.format_hours_ago({ h: String(hours) });
  return m.format_days_ago({ d: String(Math.floor(hours / 24)) });
}

export function relTimeFromISO(iso: string, nowMs: number | null): string {
  const t = Date.parse(iso);
  return Number.isNaN(t) ? m.common_em_dash() : relTime(t, nowMs);
}

export function formatDuration(seconds: number): string {
  if (seconds < 0) return m.common_em_dash();
  if (seconds < 60) return `${seconds}s`;
  const mins = Math.floor(seconds / 60);
  if (mins < 60) return `${mins}m ${seconds % 60}s`;
  const hours = Math.floor(mins / 60);
  if (hours < 24) return `${hours}h ${mins % 60}m`;
  const days = Math.floor(hours / 24);
  return `${days}d ${hours % 24}h`;
}

export function formatLocaleDateTime(ms: number, locale = intlLocale(), tz?: string): string {
  return getDateTimeFormatter(locale, tz).format(ms);
}

export function formatLocaleCount(n: number, locale = intlLocale()): string {
  return getNumberFormatter(locale).format(n);
}
