import { Chip } from "@heroui/react";
import type { AutomaticEmailKind, RecipientStatus, SendoutAutomaticKind } from "~/api/queries";
import * as m from "~/paraglide/messages.js";

export const AUTOMATIC_EMAIL_KINDS: AutomaticEmailKind[] = [
  "low_allowance",
  "allowance_exhausted",
  "allowance_restored",
];

export function isAutomaticEmailKind(value: string): value is AutomaticEmailKind {
  return (AUTOMATIC_EMAIL_KINDS as string[]).includes(value);
}

export function automaticKindLabel(kind: SendoutAutomaticKind): string {
  const labels: Record<SendoutAutomaticKind, () => string> = {
    low_allowance: m.automatic_email_kind_low_allowance,
    allowance_exhausted: m.automatic_email_kind_allowance_exhausted,
    allowance_restored: m.automatic_email_kind_allowance_restored,
    daily_traffic_report: m.traffic_report_title,
  };
  return labels[kind]();
}

export function automaticKindDescription(kind: AutomaticEmailKind): string {
  const descriptions: Record<AutomaticEmailKind, () => string> = {
    low_allowance: m.automatic_email_kind_low_allowance_desc,
    allowance_exhausted: m.automatic_email_kind_allowance_exhausted_desc,
    allowance_restored: m.automatic_email_kind_allowance_restored_desc,
  };
  return descriptions[kind]();
}

export const RECIPIENT_STATUSES: RecipientStatus[] = [
  "pending",
  "sending",
  "sent",
  "failed",
  "skipped",
  "cancelled",
];

export function languageLabel(language: string): string {
  if (language === "bilingual") return m.email_language_bilingual();
  return language === "zh-cn" ? m.email_language_zh_cn() : m.email_language_en();
}

export function audienceLabel(audience: string): string {
  if (audience === "admins") return m.email_audience_admins();
  return audience === "all" ? m.email_audience_all() : m.email_audience_single();
}

export function recipientStatusLabel(status: string): string {
  const labels: Record<string, () => string> = {
    pending: m.email_recipient_status_pending,
    sending: m.email_recipient_status_sending,
    sent: m.email_recipient_status_sent,
    failed: m.email_recipient_status_failed,
    skipped: m.email_recipient_status_skipped,
    cancelled: m.email_recipient_status_cancelled,
  };
  return (labels[status] ?? m.common_unknown)();
}

export function reasonLabel(reason: string | undefined): string {
  if (!reason) return "";
  const labels: Record<string, () => string> = {
    delivery_failed: m.email_reason_delivery_failed,
    smtp_disabled: m.email_reason_smtp_disabled,
    interrupted: m.email_reason_interrupted,
    user_ineligible: m.email_reason_user_ineligible,
    user_deleted: m.email_reason_user_deleted,
    not_admin: m.email_reason_not_admin,
  };
  return (labels[reason] ?? m.common_unknown)();
}

export function SendoutStatusChip({ status }: { status: string | undefined }) {
  const tone = status === "sending" ? "accent" : status === "completed" ? "success" : "default";
  const label =
    status === "sending"
      ? m.email_status_sending()
      : status === "completed"
        ? m.email_status_completed()
        : status === "cancelled"
          ? m.email_status_cancelled()
          : m.common_unknown();
  return (
    <Chip size="sm" variant="soft" color={tone} className="whitespace-nowrap">
      {label}
    </Chip>
  );
}

export function RecipientStatusChip({ status }: { status: string | undefined }) {
  const tone =
    status === "sent"
      ? "success"
      : status === "failed"
        ? "danger"
        : status === "pending" || status === "sending"
          ? "accent"
          : "default";
  return (
    <Chip size="sm" variant="soft" color={tone} className="whitespace-nowrap">
      {recipientStatusLabel(status ?? "")}
    </Chip>
  );
}
