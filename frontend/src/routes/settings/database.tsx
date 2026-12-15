import { createFileRoute } from "@tanstack/react-router";
import { useMemo, useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Button } from "@heroui/react";
import { requireAdmin } from "~/api/guards";
import type { components } from "~/api/schema";
import {
  databaseStatsQueryOptions,
  pruneDatabaseTraffic,
  queryErrorMessage,
  queryKeys,
} from "~/api/queries";
import { markResponsePrivate } from "~/api/ssr";
import {
  BrandLink,
  DestructiveConfirmModal,
  ErrorAlert,
  PageShell,
  PanelMessage,
  RailItem,
  RailSkeletonCell,
  RelativeTime,
  Section,
  TableSkeleton,
  Td,
  Th,
} from "~/components/ui";
import { UserMenu } from "~/components/user-menu";
import { breadcrumbStaticData } from "~/lib/breadcrumb-meta";
import { formatBytes, formatLocaleCount, formatLocaleDateTime } from "~/lib/format";
import { useActiveTimeZone } from "~/lib/use-timezone";
import * as m from "~/paraglide/messages.js";

type DatabaseStats = components["schemas"]["DatabaseStatsResponse"];
type DatabasePrune = components["schemas"]["DatabasePruneResponse"];
type StorageFile = NonNullable<NonNullable<DatabaseStats["storage"]>["files"]>[number];
type TrafficTable = NonNullable<DatabaseStats["traffic_tables"]>[number];

export const Route = createFileRoute("/settings/database")({
  beforeLoad: ({ context }) => requireAdmin(context.auth),
  staticData: breadcrumbStaticData({
    label: () => m.database_title(),
  }),
  loader: async ({ context }) => {
    markResponsePrivate();
    await Promise.allSettled([context.queryClient.ensureQueryData(databaseStatsQueryOptions())]);
  },
  component: DatabasePage,
});

function DatabasePage() {
  const { auth } = Route.useRouteContext();
  const queryClient = useQueryClient();
  const tz = useActiveTimeZone();
  const [pruneOpen, setPruneOpen] = useState(false);

  const statsQuery = useQuery(databaseStatsQueryOptions());

  const pruneMutation = useMutation({
    mutationFn: pruneDatabaseTraffic,
    onSuccess: () => {
      setPruneOpen(false);
      void queryClient.invalidateQueries({
        queryKey: queryKeys.databaseStats(),
      });
      void queryClient.invalidateQueries({
        queryKey: queryKeys.dashboardBase(),
      });
    },
  });

  const stats = statsQuery.data ?? null;
  const storage = stats?.storage ?? null;
  const files = storage?.files ?? [];
  const tables = useMemo(() => stats?.traffic_tables ?? [], [stats]);
  const pruneEligible = tables.reduce((sum, table) => sum + (table.prunable_rows ?? 0), 0);
  const retentionDays = stats?.retention_days
    ? formatLocaleCount(stats.retention_days)
    : m.common_em_dash();
  const hourly = trafficTable(tables, "traffic_hourly");
  const daily = trafficTable(tables, "traffic_daily");
  const loading = statsQuery.isPending;
  const error = statsQuery.error ? queryErrorMessage(statsQuery.error) : "";
  const pruneError = pruneMutation.error
    ? queryErrorMessage(pruneMutation.error, m.error_database_prune_network())
    : "";
  const updatedAt = statsQuery.dataUpdatedAt || null;

  function handlePruneOpenChange(open: boolean) {
    setPruneOpen(open);
    if (!open) pruneMutation.reset();
  }

  function handlePruneRequest() {
    if (pruneEligible <= 0 || pruneMutation.isPending) return;
    setPruneOpen(true);
  }

  function handlePruneConfirm() {
    pruneMutation.mutate();
  }

  return (
    <PageShell
      headerLeft={<BrandLink />}
      headerRight={
        <div className="flex items-center gap-3 text-xs text-muted">
          {updatedAt !== null && (
            <span
              className="hidden tabular-nums sm:inline"
              title={formatLocaleDateTime(updatedAt, undefined, tz)}
            >
              <RelativeTime ms={updatedAt} format={(time) => m.common_updated({ time })} />
            </span>
          )}
          <span className="hidden h-3.5 w-px bg-border sm:block" />
          {auth && <UserMenu auth={auth} />}
        </div>
      }
    >
      <ErrorAlert message={error} className="mb-4" />

      <SummaryRail
        loading={loading}
        storageBytes={storage?.total_bytes ?? 0}
        hourly={hourly?.points ?? 0}
        daily={daily?.points ?? 0}
        pruneEligible={pruneEligible}
        retentionDays={retentionDays}
      />

      <Section
        title={m.database_section_traffic_points()}
        meta={
          stats?.cutoff
            ? m.database_retention_cutoff({ cutoff: formatCutoff(stats.cutoff, tz) })
            : undefined
        }
      >
        <TrafficTableSection loading={loading} tables={tables} />
      </Section>

      <Section title={m.database_section_storage()}>
        <StorageTable loading={loading} files={files} totalBytes={storage?.total_bytes ?? 0} />
      </Section>

      <Section
        title={m.database_section_maintenance()}
        meta={m.database_maintenance_meta()}
        action={
          <Button
            size="sm"
            variant="secondary"
            isDisabled={pruneEligible <= 0 || pruneMutation.isPending}
            onPress={handlePruneRequest}
            className="border-danger text-danger hover:bg-danger-soft"
          >
            {pruneMutation.isPending
              ? m.database_prune_deleting()
              : m.database_prune_button({ days: retentionDays })}
          </Button>
        }
      >
        <MaintenancePanel
          cutoff={stats?.cutoff ?? ""}
          pruneEligible={pruneEligible}
          result={pruneMutation.data ?? null}
        />
      </Section>

      <DestructiveConfirmModal
        isOpen={pruneOpen}
        title={m.database_prune_title()}
        body={m.database_prune_confirm({
          count: formatLocaleCount(pruneEligible),
          days: retentionDays,
        })}
        confirmLabel={m.database_prune_button({ days: retentionDays })}
        pendingLabel={m.database_prune_deleting()}
        pending={pruneMutation.isPending}
        error={pruneError}
        onOpenChange={handlePruneOpenChange}
        onConfirm={handlePruneConfirm}
      />
    </PageShell>
  );
}

function SummaryRail({
  loading,
  storageBytes,
  hourly,
  daily,
  pruneEligible,
  retentionDays,
}: {
  loading: boolean;
  storageBytes: number;
  hourly: number;
  daily: number;
  pruneEligible: number;
  retentionDays: string;
}) {
  const railClassName =
    "flex flex-col divide-y divide-border rounded-lg border bg-surface sm:flex-row sm:divide-x sm:divide-y-0";

  if (loading) {
    return (
      <div className={railClassName}>
        {Array.from({ length: 4 }).map((_, i) => (
          <RailSkeletonCell key={i} labelClassName="max-w-20" valueClassName="max-w-24" />
        ))}
      </div>
    );
  }

  return (
    <div className={railClassName}>
      <RailItem label={m.database_rail_storage()}>
        <RailStat value={formatBytes(storageBytes)} hint={m.database_rail_storage_hint()} />
      </RailItem>
      <RailItem label={m.database_rail_hourly()}>
        <RailStat value={formatLocaleCount(hourly)} hint={m.database_rail_hourly_hint()} />
      </RailItem>
      <RailItem label={m.database_rail_daily()}>
        <RailStat value={formatLocaleCount(daily)} hint={m.database_rail_daily_hint()} />
      </RailItem>
      <RailItem label={m.database_rail_prune_eligible()}>
        <RailStat
          value={formatLocaleCount(pruneEligible)}
          hint={m.database_rail_prune_eligible_hint({ days: retentionDays })}
          tone={pruneEligible > 0 ? "danger" : "muted"}
        />
      </RailItem>
    </div>
  );
}

function RailStat({
  value,
  hint,
  tone = "muted",
}: {
  value: string;
  hint: string;
  tone?: "danger" | "muted";
}) {
  return (
    <>
      <p
        className={`font-mono text-[15px] tabular-nums ${tone === "danger" ? "text-danger" : "text-foreground"}`}
      >
        {value}
      </p>
      <p className="mt-0.5 truncate text-xs text-muted">{hint}</p>
    </>
  );
}

function TrafficTableSection({ loading, tables }: { loading: boolean; tables: TrafficTable[] }) {
  if (loading) return <TableSkeleton rows={2} />;
  if (tables.length === 0) return <PanelMessage>{m.database_no_traffic_tables()}</PanelMessage>;

  return (
    <div className="overflow-x-auto">
      <table className="w-full text-left text-[13px]">
        <thead className="border-b border-border bg-surface-secondary">
          <tr>
            <Th>{m.database_th_table()}</Th>
            <Th className="text-right">{m.database_th_data_points()}</Th>
            <Th className="text-right">{m.database_th_prunable()}</Th>
          </tr>
        </thead>
        <tbody className="divide-y divide-separator">
          {tables.map((table) => {
            const prunable = table.prunable_rows ?? 0;
            return (
              <tr
                key={table.table}
                className="transition-colors duration-150 hover:bg-surface-secondary"
              >
                <Td className="whitespace-nowrap">
                  <span className="font-mono text-[13px] text-foreground">
                    {table.table ?? m.common_em_dash()}
                  </span>
                  <span className="ml-2 text-xs text-muted">{tableLabel(table.table)}</span>
                </Td>
                <Td className="whitespace-nowrap text-right font-mono tabular-nums">
                  {formatLocaleCount(table.points ?? 0)}
                </Td>
                <Td
                  className={`whitespace-nowrap text-right font-mono tabular-nums ${prunable > 0 ? "text-danger" : "text-muted"}`}
                >
                  {formatLocaleCount(prunable)}
                </Td>
              </tr>
            );
          })}
        </tbody>
      </table>
    </div>
  );
}

function StorageTable({
  loading,
  files,
  totalBytes,
}: {
  loading: boolean;
  files: StorageFile[];
  totalBytes: number;
}) {
  if (loading) return <TableSkeleton rows={3} />;

  return (
    <div className="overflow-x-auto">
      <table className="w-full text-left text-[13px]">
        <thead className="border-b border-border bg-surface-secondary">
          <tr>
            <Th>{m.database_th_file()}</Th>
            <Th className="text-right">{m.database_th_size()}</Th>
          </tr>
        </thead>
        <tbody className="divide-y divide-separator">
          {files.map((file) => (
            <tr
              key={file.name}
              className="transition-colors duration-150 hover:bg-surface-secondary"
            >
              <Td className="whitespace-nowrap font-mono text-foreground">
                {file.name ?? m.common_em_dash()}
              </Td>
              <Td className="whitespace-nowrap text-right font-mono tabular-nums">
                {formatBytes(file.bytes ?? 0)}
              </Td>
            </tr>
          ))}
          <tr className="border-t border-border bg-surface-secondary">
            <Td className="whitespace-nowrap font-medium text-foreground">{m.common_total()}</Td>
            <Td className="whitespace-nowrap text-right font-mono tabular-nums">
              {formatBytes(totalBytes)}
            </Td>
          </tr>
        </tbody>
      </table>
    </div>
  );
}

function MaintenancePanel({
  cutoff,
  pruneEligible,
  result,
}: {
  cutoff: string;
  pruneEligible: number;
  result: DatabasePrune | null;
}) {
  const tz = useActiveTimeZone();
  const deleted = result?.deleted ?? [];
  const deletedTotal = deleted.reduce((sum, row) => sum + (row.deleted_rows ?? 0), 0);

  return (
    <div className="divide-y divide-separator">
      <div className="px-4 py-3 text-[13px] text-muted">
        {m.database_maintenance_eligible({
          bucketField: "bucket",
          cutoff: cutoff ? formatCutoff(cutoff, tz) : m.common_em_dash(),
          count: formatLocaleCount(pruneEligible),
        })}
      </div>
      {result && (
        <div className="px-4 py-3 text-[13px] text-foreground">
          {m.database_maintenance_deleted({ count: formatLocaleCount(deletedTotal) })}
          <div className="mt-2 flex flex-wrap gap-x-4 gap-y-1 text-xs text-muted">
            {deleted.map((row) => (
              <span key={row.table} className="font-mono tabular-nums">
                {m.database_maintenance_deleted_row({
                  table: row.table ?? m.common_em_dash(),
                  count: formatLocaleCount(row.deleted_rows ?? 0),
                })}
              </span>
            ))}
          </div>
        </div>
      )}
    </div>
  );
}

function trafficTable(tables: TrafficTable[], tableName: string): TrafficTable | null {
  return tables.find((table) => table.table === tableName) ?? null;
}

function tableLabel(table?: string): string {
  if (table === "traffic_hourly") return m.database_table_hour_buckets();
  if (table === "traffic_daily") return m.database_table_day_buckets();
  return "";
}

function formatCutoff(value: string, tz: string): string {
  const parsed = Date.parse(value);
  if (Number.isNaN(parsed)) return value;
  return formatLocaleDateTime(parsed, undefined, tz);
}
