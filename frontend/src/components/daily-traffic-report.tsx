import { useQuery } from "@tanstack/react-query";
import { useForm } from "@tanstack/react-form";
import { Link } from "@tanstack/react-router";
import { Alert, Button, ComboBox, Input, Label, ListBox, Switch, type Key } from "@heroui/react";
import {
  dailyTrafficReportQueryOptions,
  queryErrorMessage,
  useSendDailyTrafficReportTest,
  useUpdateDailyTrafficReport,
  type DailyTrafficReport,
} from "~/api/queries";
import { languageLabel } from "~/components/email-sendouts";
import {
  CheckboxListField,
  ErrorAlert,
  Section,
  SelectField,
  TableSkeleton,
} from "~/components/ui";
import type { SendoutLanguage } from "~/emails/service-email-frame";
import { formatLocaleDateTime } from "~/lib/format";
import { FALLBACK_TIME_ZONE } from "~/lib/timezone";
import { useMounted } from "~/lib/use-mounted";
import { useActiveTimeZone } from "~/lib/use-timezone";
import * as m from "~/paraglide/messages.js";
import { getLocale } from "~/paraglide/runtime.js";

type ReportValues = {
  recipientIds: string[];
  language: SendoutLanguage;
  sendHour: number;
  timeZone: string;
};

const HOUR_OPTIONS = Array.from({ length: 24 }, (_, hour) => ({
  value: String(hour),
  label: `${String(hour).padStart(2, "0")}:00`,
}));

export function DailyTrafficReportSection() {
  const reportQuery = useQuery(dailyTrafficReportQueryOptions());

  return (
    <Section title={m.traffic_report_title()}>
      {reportQuery.data ? (
        <ReportForm report={reportQuery.data} />
      ) : reportQuery.error ? (
        <ErrorAlert message={queryErrorMessage(reportQuery.error)} className="m-4" />
      ) : (
        <TableSkeleton rows={4} />
      )}
    </Section>
  );
}

// Language and time zone are empty until the first save, so the admin's own
// interface settings are suggested.
function reportValues(report: DailyTrafficReport, activeTimeZone: string): ReportValues {
  return {
    recipientIds: (report.recipients ?? []).filter((r) => r.selected).map((r) => r.id),
    language: report.language ?? getLocale(),
    sendHour: report.send_hour,
    timeZone: report.time_zone ?? activeTimeZone,
  };
}

function ReportForm({ report }: { report: DailyTrafficReport }) {
  const activeTimeZone = useActiveTimeZone();
  const updateMutation = useUpdateDailyTrafficReport();
  const testMutation = useSendDailyTrafficReportTest();
  const recipients = report.recipients ?? [];
  const eligibleIds = new Set(recipients.filter((r) => r.eligible).map((r) => r.id));
  const canReceive = (ids: string[]) => ids.some((id) => eligibleIds.has(id));

  const form = useForm({
    defaultValues: reportValues(report, activeTimeZone),
    onSubmit: ({ value }) => save(value, report.enabled),
  });

  async function save(values: ReportValues, enabled: boolean) {
    try {
      const saved = await updateMutation.mutateAsync({
        enabled,
        recipient_ids: values.recipientIds,
        language: values.language,
        send_hour: values.sendHour,
        time_zone: values.timeZone,
      });
      form.reset(reportValues(saved, activeTimeZone));
    } catch {
      // The mutation owns rendering the submission error.
    }
  }

  function toggle(enabled: boolean) {
    // Turning off leaves unsaved edits in the form alone.
    if (enabled) void save(form.state.values, true);
    else updateMutation.mutate({ enabled: false });
  }

  return (
    <form
      className="flex flex-col gap-4 px-4 py-3.5"
      onSubmit={(event) => {
        event.preventDefault();
        void form.handleSubmit();
      }}
    >
      <form.Subscribe selector={(s) => canReceive(s.values.recipientIds)}>
        {(hasRecipient) => (
          <div>
            <div className="flex items-start justify-between gap-4">
              <p className="min-w-0 max-w-xl text-xs text-muted">{m.traffic_report_desc()}</p>
              <Switch
                className="shrink-0"
                aria-label={m.traffic_report_title()}
                isSelected={report.enabled}
                isDisabled={updateMutation.isPending || (!report.enabled && !hasRecipient)}
                onChange={toggle}
              >
                <Switch.Content>
                  <Switch.Control>
                    <Switch.Thumb />
                  </Switch.Control>
                  <span className="text-xs text-muted">
                    {report.enabled ? m.automatic_emails_on() : m.automatic_emails_off()}
                  </span>
                </Switch.Content>
              </Switch>
            </div>
            <ReportStatus report={report} timeZone={activeTimeZone} hasRecipient={hasRecipient} />
          </div>
        )}
      </form.Subscribe>

      <form.Field name="recipientIds">
        {(field) => (
          <CheckboxListField
            label={m.traffic_report_recipients()}
            description={m.traffic_report_recipients_hint()}
            emptyLabel={m.traffic_report_recipients_empty()}
            values={field.state.value}
            onChange={field.handleChange}
            options={recipients.map((recipient) => ({
              id: recipient.id,
              name: recipient.email,
              note: recipient.eligible ? undefined : m.traffic_report_recipient_ineligible(),
            }))}
          />
        )}
      </form.Field>

      <div className="grid gap-4 sm:grid-cols-3">
        <form.Field name="language">
          {(field) => (
            <SelectField
              fullWidth
              label={m.traffic_report_language()}
              value={field.state.value}
              onChange={(value) => field.handleChange(value as SendoutLanguage)}
              options={(["en", "zh-cn"] as const).map((language) => ({
                value: language,
                label: languageLabel(language),
              }))}
            />
          )}
        </form.Field>
        <form.Field name="sendHour">
          {(field) => (
            <SelectField
              fullWidth
              label={m.traffic_report_send_hour()}
              value={String(field.state.value)}
              onChange={(value) => field.handleChange(Number(value))}
              options={HOUR_OPTIONS}
            />
          )}
        </form.Field>
        <form.Field name="timeZone">
          {(field) => <TimeZoneField value={field.state.value} onChange={field.handleChange} />}
        </form.Field>
      </div>

      <ErrorAlert message={updateMutation.error ? queryErrorMessage(updateMutation.error) : ""} />
      <ErrorAlert message={testMutation.error ? queryErrorMessage(testMutation.error) : ""} />

      <form.Subscribe
        selector={(s) => ({
          unchanged: s.isDefaultValue,
          hasRecipient: canReceive(s.values.recipientIds),
        })}
      >
        {({ unchanged, hasRecipient }) => (
          <div className="flex flex-wrap items-center gap-3">
            <Button
              type="submit"
              variant="primary"
              isPending={updateMutation.isPending}
              isDisabled={
                unchanged || updateMutation.isPending || (report.enabled && !hasRecipient)
              }
            >
              {m.traffic_report_save()}
            </Button>
            <Button
              variant="secondary"
              isPending={testMutation.isPending}
              isDisabled={!report.smtp_enabled || testMutation.isPending}
              onPress={() => {
                const { language, timeZone } = form.state.values;
                testMutation.mutate({ language, time_zone: timeZone });
              }}
            >
              {m.traffic_report_test()}
            </Button>
            {testMutation.data ? (
              <p role="status" className="text-xs text-muted">
                {m.traffic_report_test_queued({ email: testMutation.data.created_by_email })}{" "}
                <Link
                  to="/settings/emails/$sendoutId"
                  params={{ sendoutId: testMutation.data.id }}
                  className="rounded-sm font-medium text-accent hover:opacity-80 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-focus"
                >
                  {m.traffic_report_test_view()}
                </Link>
              </p>
            ) : null}
          </div>
        )}
      </form.Subscribe>
    </form>
  );
}

function ReportStatus({
  hasRecipient,
  report,
  timeZone,
}: {
  hasRecipient: boolean;
  report: DailyTrafficReport;
  timeZone: string;
}) {
  if (report.enabled) {
    if (!report.next_send_at) return null;
    const zone = report.time_zone ?? timeZone;
    const time = `${formatLocaleDateTime(Date.parse(report.next_send_at), undefined, zone)} (${zone})`;
    return (
      <p className="mt-1 text-xs tabular-nums text-muted">{m.traffic_report_next({ time })}</p>
    );
  }
  return (
    <>
      {report.auto_disabled_at ? (
        <Alert status="warning" className="mt-3">
          <Alert.Indicator />
          <Alert.Content>
            <Alert.Title>
              {m.traffic_report_auto_disabled({
                time: formatLocaleDateTime(
                  Date.parse(report.auto_disabled_at),
                  undefined,
                  timeZone
                ),
              })}
            </Alert.Title>
          </Alert.Content>
        </Alert>
      ) : null}
      {hasRecipient ? null : (
        <p className="mt-1 text-xs text-muted">{m.traffic_report_needs_recipient()}</p>
      )}
    </>
  );
}

function TimeZoneField({ value, onChange }: { value: string; onChange: (value: string) => void }) {
  // Server and browser can know different zones, so the full list waits for hydration.
  const mounted = useMounted();
  const known = mounted ? Intl.supportedValuesOf("timeZone") : [];
  const zones = [...new Set([value, FALLBACK_TIME_ZONE, ...known])].sort();

  return (
    <ComboBox
      selectedKey={value}
      onSelectionChange={(key: Key | null) => {
        if (key !== null) onChange(String(key));
      }}
    >
      <Label>{m.traffic_report_time_zone()}</Label>
      <ComboBox.InputGroup>
        <Input />
        <ComboBox.Trigger />
      </ComboBox.InputGroup>
      <ComboBox.Popover>
        <ListBox
          renderEmptyState={() => (
            <p className="px-3 py-2 text-xs text-muted">{m.traffic_report_time_zone_empty()}</p>
          )}
        >
          {zones.map((zone) => (
            <ListBox.Item key={zone} id={zone} textValue={zone}>
              {zone}
              <ListBox.ItemIndicator />
            </ListBox.Item>
          ))}
        </ListBox>
      </ComboBox.Popover>
    </ComboBox>
  );
}
