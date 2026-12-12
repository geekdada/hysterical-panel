import { useMemo, useState, type ReactNode } from "react";
import { keepPreviousData, useQuery } from "@tanstack/react-query";
import {
  getCoreRowModel,
  getSortedRowModel,
  useReactTable,
  type ColumnDef,
  type SortingState,
} from "@tanstack/react-table";
import { Link, createFileRoute, redirect, useNavigate } from "@tanstack/react-router";
import { Alert, Button } from "@heroui/react";
import { ChevronRight } from "@gravity-ui/icons";
import type { components } from "~/api/schema";
import {
  dashboardNodeTrafficQueryOptions,
  dashboardNodesQueryOptions,
  dashboardTrafficQueryOptions,
  alertSummaryQueryOptions,
  queryErrorMessage,
  userStatsQueryOptions,
  type TrafficRangeQuery,
} from "~/api/queries";
import { markResponsePrivate } from "~/api/ssr";
import {
  Brand,
  Dot,
  ErrorAlert,
  PageShell,
  PanelMessage,
  RelativeTime,
  Section,
  SortableTh,
  TableSkeleton,
  Td,
  Teaching,
  Th,
} from "~/components/ui";
import { UserMenu } from "~/components/user-menu";
import { SpeedSparkline } from "~/components/speed-sparkline";
import {
  formatBytes,
  formatBytesParts,
  formatBytesPerSecond,
  formatBytesPerSecondParts,
  formatLocaleDateTime,
  type FormattedByteParts,
} from "~/lib/format";
import { useAnimatedNumber } from "~/lib/use-animated-number";
import { useSpeedHistory } from "~/lib/use-speed-history";
import {
  defaultLocalTrafficRange,
  toTrafficRangeQuery,
  type TrafficRangeShortcut,
  trafficShortcutRange,
} from "~/lib/traffic-range";
import { FALLBACK_TIME_ZONE } from "~/lib/timezone";
import { useActiveTimeZone } from "~/lib/use-timezone";
import { parseDashboardSearch } from "~/lib/dashboard-search";
import {
  defaultUsersListSearch,
  isSortDesc,
  sortColumnId,
  type UsersListSearch,
} from "~/lib/users-list-search";
import { cn } from "~/lib/cn";
import * as m from "~/paraglide/messages.js";

type Node = components["schemas"]["Node"];
type NodeTodayTraffic = NonNullable<
  components["schemas"]["PanelNodeTrafficResponse"]["by_node"]
>[number];
type NodeTableRow = {
  node: Node;
  rxSpeed: number;
  status: string;
  todayTotal: number;
  todayTraffic?: NodeTodayTraffic;
  txSpeed: number;
};

type TrafficPeriod = "today" | "t-1" | "7d";

const TRAFFIC_PERIOD_LABELS: Record<TrafficPeriod, string> = {
  today: "T",
  "t-1": "T-1",
  "7d": "7d",
};

// Map the dashboard's compact period toggle onto the range-based traffic API.
const TRAFFIC_PERIOD_SHORTCUT: Record<TrafficPeriod, TrafficRangeShortcut> = {
  today: "today",
  "t-1": "yesterday",
  "7d": "last-7d",
};

function dashboardTrafficRangeQuery(period: TrafficPeriod, tz: string): TrafficRangeQuery {
  return toTrafficRangeQuery(trafficShortcutRange(TRAFFIC_PERIOD_SHORTCUT[period], tz), tz);
}

function dashboardNodeTrafficRangeQuery(tz: string): TrafficRangeQuery {
  return toTrafficRangeQuery(defaultLocalTrafficRange(tz), tz);
}

export const Route = createFileRoute("/")({
  validateSearch: parseDashboardSearch,
  beforeLoad: ({ context }) => {
    if (!context.auth) {
      throw redirect({ to: "/login" });
    }
    if (context.auth.user.role !== "admin") {
      throw redirect({
        to: "/users/$userId",
        params: { userId: context.auth.user.id },
      });
    }
  },
  loader: async ({ context }) => {
    markResponsePrivate();
    const tz = context.timeZone ?? FALLBACK_TIME_ZONE;
    await Promise.allSettled([
      context.queryClient.ensureQueryData(dashboardNodesQueryOptions()),
      context.queryClient.ensureQueryData(userStatsQueryOptions()),
      context.queryClient.ensureQueryData(
        dashboardTrafficQueryOptions(dashboardTrafficRangeQuery("today", tz))
      ),
      context.queryClient.ensureQueryData(
        dashboardNodeTrafficQueryOptions(dashboardNodeTrafficRangeQuery(tz))
      ),
      context.queryClient.ensureQueryData(alertSummaryQueryOptions()),
    ]);
  },
  component: DashboardPage,
});

function DashboardPage() {
  const { auth } = Route.useRouteContext();
  const { sort } = Route.useSearch();
  const navigate = useNavigate();
  const isAdmin = auth?.user.role === "admin";
  const tz = useActiveTimeZone();
  const [trafficPeriod, setTrafficPeriod] = useState<TrafficPeriod>("today");

  const nodeTrafficQuery = dashboardNodeTrafficRangeQuery(tz);
  const trafficRangeQuery = dashboardTrafficRangeQuery(trafficPeriod, tz);
  const nodesQuery = useQuery(dashboardNodesQueryOptions());
  const userStatsQuery = useQuery(userStatsQueryOptions());
  const trafficQuery = useQuery({
    ...dashboardTrafficQueryOptions(trafficRangeQuery),
    // Switching period keeps the old totals on screen instead of flashing the skeleton.
    placeholderData: keepPreviousData,
  });
  const nodeTrafficSummaryQuery = useQuery(dashboardNodeTrafficQueryOptions(nodeTrafficQuery));
  const alertSummaryQuery = useQuery(alertSummaryQueryOptions());

  const nodes = nodesQuery.data ?? [];
  const userStats = userStatsQuery.data ?? null;
  const panelTraffic = trafficQuery.data ?? null;
  const nodeTrafficSummary = nodeTrafficSummaryQuery.data ?? null;
  const nodesLoading = nodesQuery.isPending;
  const usersLoading = userStatsQuery.isPending;
  const trafficLoading = trafficQuery.isPending;
  const nodeTrafficLoading = nodeTrafficSummaryQuery.isPending;
  const nodesError = nodesQuery.error ? queryErrorMessage(nodesQuery.error) : "";
  const usersError = userStatsQuery.error ? queryErrorMessage(userStatsQuery.error) : "";
  const trafficError = trafficQuery.error ? queryErrorMessage(trafficQuery.error) : "";
  const nodeTrafficError = nodeTrafficSummaryQuery.error
    ? queryErrorMessage(nodeTrafficSummaryQuery.error)
    : "";
  const queryErrors = [
    {
      key: "nodes",
      message: nodesError ? m.error_prefix_nodes({ message: nodesError }) : "",
    },
    {
      key: "nodeTraffic",
      message: nodeTrafficError ? m.error_prefix_node_traffic({ message: nodeTrafficError }) : "",
    },
    {
      key: "users",
      message: usersError ? m.error_prefix_users({ message: usersError }) : "",
    },
    {
      key: "traffic",
      message: trafficError ? m.error_prefix_traffic({ message: trafficError }) : "",
    },
  ].filter((err) => err.message);
  const updatedAt =
    Math.max(
      nodesQuery.dataUpdatedAt,
      userStatsQuery.dataUpdatedAt,
      trafficQuery.dataUpdatedAt,
      nodeTrafficSummaryQuery.dataUpdatedAt,
      alertSummaryQuery.dataUpdatedAt
    ) || null;
  const nodeTrafficById = useMemo(() => {
    const byId = new Map<string, NodeTodayTraffic>();
    for (const row of nodeTrafficSummary?.by_node ?? []) {
      const id = row.node?.id;
      if (id) byId.set(id, row);
    }
    return byId;
  }, [nodeTrafficSummary]);
  const enabledNodes = nodes.filter((n) => n.enabled);
  const healthyNodes = enabledNodes.filter((n) => n.health === "ok");
  const hasCriticalAlerts = (alertSummaryQuery.data?.critical ?? 0) > 0;
  const totalTx = panelTraffic?.total?.tx ?? 0;
  const totalRx = panelTraffic?.total?.rx ?? 0;
  const totalTxSpeed = enabledNodes.reduce((sum, n) => sum + (n.current_tx_speed ?? 0), 0);
  const totalRxSpeed = enabledNodes.reduce((sum, n) => sum + (n.current_rx_speed ?? 0), 0);
  const speedSamples = useSpeedHistory({
    enabled: !nodesLoading && !nodesError,
    rx: totalRxSpeed,
    tx: totalTxSpeed,
    updatedAt: nodesQuery.dataUpdatedAt,
  });
  const displayTxSpeed = Math.round(useAnimatedNumber(totalTxSpeed));
  const displayRxSpeed = Math.round(useAnimatedNumber(totalRxSpeed));
  const txSpeedParts = formatBytesPerSecondParts(displayTxSpeed);
  const rxSpeedParts = formatBytesPerSecondParts(displayRxSpeed);
  const totalTrafficParts = formatBytesParts(totalTx + totalRx);

  return (
    <PageShell
      headerLeft={<Brand />}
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
      {queryErrors.map((error) => (
        <ErrorAlert key={error.key} message={error.message} className="mb-4" />
      ))}

      {(alertSummaryQuery.data?.total ?? 0) > 0 ? (
        <Alert status={hasCriticalAlerts ? "danger" : "warning"} className="mb-4 items-center">
          <Alert.Indicator />
          <Alert.Content>
            <Alert.Title>
              {m.monitoring_active_summary({ count: String(alertSummaryQuery.data?.total ?? 0) })}
            </Alert.Title>
          </Alert.Content>
          <Link
            to="/settings/monitoring"
            className="shrink-0 rounded-sm text-xs text-muted underline-offset-2 hover:text-accent hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-focus"
          >
            {m.nav_monitoring()} →
          </Link>
        </Alert>
      ) : null}

      {/* Summary rail: one connected strip, not free-floating metric cards. */}
      <div className="grid grid-cols-1 overflow-hidden rounded-lg border border-border bg-surface sm:grid-cols-2 lg:grid-cols-[minmax(0,0.6fr)_minmax(0,0.6fr)_minmax(0,1.65fr)_minmax(0,1.15fr)]">
        <Stat
          label={m.nav_nodes()}
          loading={nodesLoading}
          value={
            nodesError ? (
              "—"
            ) : (
              <>
                {healthyNodes.length}
                <span className="font-normal text-muted">/{enabledNodes.length}</span>
              </>
            )
          }
        />
        <Stat
          className="border-t border-border sm:border-t-0 sm:border-l"
          label={m.nav_users_label()}
          loading={usersLoading}
          value={usersError ? "—" : (userStats?.total ?? 0)}
          href="/users"
          linkSearch={defaultUsersListSearch()}
        >
          {usersError ? <span className="text-danger">{m.common_unavailable()}</span> : null}
        </Stat>
        <Stat
          className="border-t border-border lg:border-t-0 lg:border-l"
          label={m.dashboard_live_speed()}
          loading={nodesLoading}
          wideSkeleton
          valueClassName="flex w-full flex-wrap items-baseline gap-x-3.5 gap-y-0.5 pr-[34%]"
          value={
            nodesError ? (
              "—"
            ) : (
              <>
                <span className="inline-flex items-baseline whitespace-nowrap">
                  <span className="mr-1 font-mono text-xs font-normal text-muted">↑</span>
                  <FormattedMetric parts={txSpeedParts} />
                </span>
                <span className="inline-flex items-baseline whitespace-nowrap">
                  <span className="mr-1 font-mono text-xs font-normal text-accent">↓</span>
                  <FormattedMetric parts={rxSpeedParts} />
                </span>
              </>
            )
          }
          overlay={
            !nodesLoading && !nodesError ? (
              <SpeedSparkline
                samples={speedSamples}
                className="absolute right-0 bottom-0 h-14 w-1/3"
              />
            ) : null
          }
        >
          {nodesError ? <span className="text-danger">{m.common_unavailable()}</span> : null}
        </Stat>
        <Stat
          className="border-t border-border sm:border-l lg:border-t-0"
          label={m.nav_traffic()}
          loading={trafficLoading}
          wideSkeleton
          refreshing={trafficQuery.isPlaceholderData}
          value={trafficError ? "—" : <FormattedMetric parts={totalTrafficParts} />}
          headerAction={<TrafficPeriodToggle value={trafficPeriod} onChange={setTrafficPeriod} />}
        >
          {trafficError ? (
            <span className="text-danger">{m.common_unavailable()}</span>
          ) : (
            <span className="font-mono">
              <span className="text-muted">↑</span> {formatBytes(totalTx)}
              <span className="mx-1.5 opacity-40">·</span>
              <span className="text-muted">↓</span> {formatBytes(totalRx)}
            </span>
          )}
        </Stat>
      </div>

      <Section
        title={m.nav_nodes()}
        action={
          isAdmin ? (
            <Button size="sm" variant="secondary" onPress={() => navigate({ to: "/nodes/new" })}>
              {m.dashboard_add_node()}
            </Button>
          ) : undefined
        }
      >
        {nodesLoading ? (
          <TableSkeleton />
        ) : nodes.length > 0 ? (
          <NodesTable
            nodes={nodes}
            sort={sort}
            todayTrafficByNode={nodeTrafficById}
            todayTrafficLoading={nodeTrafficLoading}
            todayTrafficUnavailable={Boolean(nodeTrafficError)}
          />
        ) : nodesError ? (
          <PanelMessage>{m.dashboard_couldnt_load_nodes()}</PanelMessage>
        ) : (
          <Teaching
            title={m.dashboard_no_nodes_title()}
            hint={m.dashboard_no_nodes_hint()}
            action={
              isAdmin ? (
                <Button size="sm" variant="primary" onPress={() => navigate({ to: "/nodes/new" })}>
                  {m.dashboard_add_first_node()}
                </Button>
              ) : undefined
            }
          />
        )}
      </Section>
    </PageShell>
  );
}

/* ── Layout primitives ─────────────────────────────────────────────────── */

function TrafficPeriodToggle({
  value,
  onChange,
}: {
  value: TrafficPeriod;
  onChange: (p: TrafficPeriod) => void;
}) {
  const opts: TrafficPeriod[] = ["today", "t-1", "7d"];
  const selectedIndex = opts.indexOf(value);
  return (
    // Equal-width cells let the indicator slide with transform alone, no measuring.
    <div className="relative inline-grid shrink-0 grid-cols-3 rounded-lg border p-0.5">
      <span
        aria-hidden
        className="absolute inset-y-0.5 left-0.5 w-[calc((100%-0.25rem)/3)] rounded-sm bg-surface-secondary transition-transform duration-200 ease-[cubic-bezier(0.645,0.045,0.355,1)] motion-reduce:transition-none"
        style={{ transform: `translateX(${selectedIndex * 100}%)` }}
      />
      {opts.map((o) => (
        <button
          key={o}
          type="button"
          onClick={() => onChange(o)}
          className={cn(
            "relative cursor-pointer rounded-sm px-1.5 py-0.5 text-[10px] font-medium transition-colors duration-150 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-focus",
            value === o ? "text-foreground" : "text-muted hover:text-foreground"
          )}
          aria-pressed={value === o}
        >
          {TRAFFIC_PERIOD_LABELS[o]}
        </button>
      ))}
    </div>
  );
}

function FormattedMetric({ parts }: { parts: FormattedByteParts }) {
  return (
    <>
      {parts.value}
      <span className="ml-1 font-mono text-xs font-normal text-muted">{parts.unit}</span>
    </>
  );
}

function Stat({
  className,
  label,
  value,
  valueClassName,
  loading,
  wideSkeleton = false,
  refreshing = false,
  children,
  headerAction,
  overlay,
  href,
  linkSearch,
}: {
  className?: string;
  label: string;
  value: ReactNode;
  valueClassName?: string;
  loading: boolean;
  wideSkeleton?: boolean;
  refreshing?: boolean;
  children?: ReactNode;
  headerAction?: ReactNode;
  overlay?: ReactNode;
  href?: string;
  linkSearch?: UsersListSearch;
}) {
  const header = (
    <div className="text-[11px] font-medium uppercase tracking-wider text-muted">{label}</div>
  );
  const body = loading ? (
    <StatSkeleton wide={wideSkeleton} withDetail={Boolean(children)} />
  ) : (
    <div
      className={cn(
        "transition-opacity duration-150 motion-reduce:transition-none",
        refreshing && "opacity-50"
      )}
    >
      <div className="mt-0.5 flex items-baseline gap-2">
        <span
          className={cn(
            "text-xl font-semibold tabular-nums",
            valueClassName ?? "whitespace-nowrap"
          )}
        >
          {value}
        </span>
      </div>
      {children && (
        <div className="mt-1 whitespace-nowrap text-xs tabular-nums text-muted">{children}</div>
      )}
    </div>
  );

  if (href) {
    // The whole cell is the target so the drill-down reads as a row link, not a stray number.
    return (
      <Link
        to={href}
        search={linkSearch}
        className={cn(
          "group relative bg-surface px-4 py-3 transition-colors duration-150 hover:bg-surface-secondary focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-focus",
          className
        )}
      >
        <ChevronRight
          className="absolute top-3 right-4 size-4 text-muted transition-[color,transform] duration-150 ease-out group-hover:translate-x-0.5 group-hover:text-foreground"
          aria-hidden
        />
        {header}
        {body}
      </Link>
    );
  }

  return (
    <div className={cn("relative overflow-hidden bg-surface px-4 py-3", className)}>
      {overlay}
      {headerAction ? <div className="absolute top-3 right-4 z-10">{headerAction}</div> : null}
      <div className="relative z-10">
        {header}
        {body}
      </div>
    </div>
  );
}

// Row boxes match the text-xl (28px) value and text-xs (16px) detail lines exactly.
function StatSkeleton({ wide, withDetail }: { wide: boolean; withDetail: boolean }) {
  return (
    <div aria-hidden>
      <div className="mt-0.5 flex h-7 items-center">
        <div
          className={`h-5 animate-pulse rounded bg-surface-secondary ${wide ? "w-20" : "w-9"}`}
        />
      </div>
      {withDetail && (
        <div className="mt-1 flex h-4 items-center">
          <div
            className={`h-3 animate-pulse rounded bg-surface-secondary ${wide ? "w-28" : "w-16"}`}
          />
        </div>
      )}
    </div>
  );
}

/* ── Tables ────────────────────────────────────────────────────────────── */

function NodesTable({
  nodes,
  sort,
  todayTrafficByNode,
  todayTrafficLoading,
  todayTrafficUnavailable,
}: {
  nodes: Node[];
  sort: string;
  todayTrafficByNode: Map<string, NodeTodayTraffic>;
  todayTrafficLoading: boolean;
  todayTrafficUnavailable: boolean;
}) {
  const routerNavigate = useNavigate({ from: Route.fullPath });
  const updateSearch: typeof routerNavigate = (options) =>
    routerNavigate({ ...options, replace: true });
  const sorting = useMemo<SortingState>(
    () => [{ id: sortColumnId(sort), desc: isSortDesc(sort) }],
    [sort]
  );
  const rows = useMemo<NodeTableRow[]>(
    () =>
      nodes.map((node) => {
        const todayTraffic = node.id ? todayTrafficByNode.get(node.id) : undefined;
        return {
          node,
          rxSpeed: node.enabled ? (node.current_rx_speed ?? 0) : 0,
          status: nodeStatusSortValue(node),
          todayTotal: (todayTraffic?.tx ?? 0) + (todayTraffic?.rx ?? 0),
          todayTraffic,
          txSpeed: node.enabled ? (node.current_tx_speed ?? 0) : 0,
        };
      }),
    [nodes, todayTrafficByNode]
  );
  const columns = useMemo<ColumnDef<NodeTableRow>[]>(
    () => [
      {
        accessorFn: (row) => row.node.name ?? "",
        id: "name",
        sortDescFirst: false,
      },
      {
        accessorFn: (row) => row.todayTotal,
        id: "today",
        sortDescFirst: false,
      },
      {
        accessorKey: "txSpeed",
        id: "tx_speed",
        sortDescFirst: false,
      },
      {
        accessorKey: "rxSpeed",
        id: "rx_speed",
        sortDescFirst: false,
      },
      {
        accessorFn: (row) => row.status,
        id: "status",
        sortDescFirst: false,
      },
    ],
    []
  );
  const table = useReactTable({
    columns,
    data: rows,
    enableMultiSort: false,
    enableSortingRemoval: false,
    getCoreRowModel: getCoreRowModel(),
    getSortedRowModel: getSortedRowModel(),
    onSortingChange: (updater) => {
      const next = typeof updater === "function" ? updater(sorting) : updater;
      const first = next[0];
      if (!first) return;
      updateSearch({
        search: (prev) => ({ ...prev, sort: first.desc ? `-${first.id}` : first.id }),
      });
    },
    state: { sorting },
  });

  return (
    <div className="overflow-x-auto">
      <table className="w-full border-collapse text-[13px]">
        <thead>
          <tr className="border-b border-border bg-surface-secondary text-left">
            <SortableTh column={table.getColumn("name")!}>{m.common_name()}</SortableTh>
            <SortableTh column={table.getColumn("today")!} align="right" className="text-right">
              {m.dashboard_today()}
            </SortableTh>
            <SortableTh column={table.getColumn("tx_speed")!} align="right" className="text-right">
              {m.dashboard_tx_speed()}
            </SortableTh>
            <SortableTh column={table.getColumn("rx_speed")!} align="right" className="text-right">
              {m.dashboard_rx_speed()}
            </SortableTh>
            <Th className="text-right">{m.dashboard_last_poll()}</Th>
            <SortableTh column={table.getColumn("status")!} align="right" className="text-right">
              {m.common_status()}
            </SortableTh>
          </tr>
        </thead>
        <tbody className="divide-y divide-separator">
          {table.getRowModel().rows.map((row) => {
            const { node, rxSpeed, todayTraffic, txSpeed } = row.original;
            const enabled = node.enabled ?? false;
            const health = node.health ?? "never";
            const tone = !enabled
              ? "idle"
              : health === "ok"
                ? "ok"
                : health === "error"
                  ? "error"
                  : "idle";
            return (
              <tr
                key={node.id}
                className={`transition-colors duration-150 hover:bg-surface-secondary ${enabled ? "" : "opacity-60"}`}
              >
                <Td>
                  <div className="flex items-center gap-2.5">
                    <Dot tone={tone} title={enabled ? health : m.common_disabled()} />
                    <Link
                      to="/nodes/$nodeId"
                      params={{ nodeId: node.id ?? "" }}
                      className="block max-w-[180px] truncate rounded-sm font-medium underline-offset-2 hover:text-accent hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-focus"
                    >
                      {node.name || m.common_em_dash()}
                    </Link>
                  </div>
                </Td>
                <Td className="whitespace-nowrap text-right">
                  <NodeTodayUsage
                    loading={todayTrafficLoading}
                    unavailable={todayTrafficUnavailable}
                    traffic={todayTraffic}
                  />
                </Td>
                <Td className="whitespace-nowrap text-right font-mono text-xs tabular-nums">
                  <span className="text-muted">↑</span> {formatBytesPerSecond(txSpeed)}
                </Td>
                <Td className="whitespace-nowrap text-right font-mono text-xs tabular-nums">
                  <span className="text-muted">↓</span> {formatBytesPerSecond(rxSpeed)}
                </Td>
                <Td className="whitespace-nowrap text-right font-mono text-xs tabular-nums text-muted">
                  {node.last_polled_at ? (
                    <RelativeTime iso={node.last_polled_at} />
                  ) : (
                    m.common_em_dash()
                  )}
                </Td>
                <Td className="text-right">
                  <NodeState enabled={enabled} health={health} lastError={node.last_error} />
                </Td>
              </tr>
            );
          })}
        </tbody>
      </table>
    </div>
  );
}

function nodeStatusSortValue(node: Node): string {
  if (!(node.enabled ?? false)) {
    return "disabled";
  }
  const health = node.health ?? "never";
  if (health === "ok") {
    return "healthy";
  }
  if (health === "error") {
    return "error";
  }
  return "never polled";
}

function NodeTodayUsage({
  loading,
  unavailable,
  traffic,
}: {
  loading: boolean;
  unavailable: boolean;
  traffic?: NodeTodayTraffic;
}) {
  if (loading) {
    return (
      <span
        className="ml-auto block h-3 w-14 animate-pulse rounded bg-surface-secondary"
        aria-hidden
      />
    );
  }
  if (unavailable) {
    return <span className="font-mono text-xs text-muted">{m.common_em_dash()}</span>;
  }

  const tx = traffic?.tx ?? 0;
  const rx = traffic?.rx ?? 0;
  return (
    <span
      className="font-mono text-xs tabular-nums"
      title={m.dashboard_node_traffic_title({ tx: formatBytes(tx), rx: formatBytes(rx) })}
    >
      {formatBytes(tx + rx)}
    </span>
  );
}

function NodeState({
  enabled,
  health,
  lastError,
}: {
  enabled: boolean;
  health: string;
  lastError?: string;
}) {
  if (!enabled) {
    return <span className="text-xs text-muted">{m.common_disabled()}</span>;
  }
  if (health === "error") {
    const msg = lastError || m.common_error();
    return (
      <span className="block max-w-[260px] truncate text-xs text-danger" title={msg}>
        {msg}
      </span>
    );
  }
  if (health === "ok") {
    return <span className="text-xs text-muted">{m.common_healthy()}</span>;
  }
  return <span className="text-xs text-muted">{m.common_never_polled()}</span>;
}
