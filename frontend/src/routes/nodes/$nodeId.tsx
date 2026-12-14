import { useEffect, useState, type ReactNode } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Link, createFileRoute, useNavigate } from "@tanstack/react-router";
import { useForm } from "@tanstack/react-form";
import { Button, Chip, FieldError, Input, Modal, TextField } from "@heroui/react";
import { requireAdmin } from "~/api/guards";
import type { components } from "~/api/schema";
import {
  deleteNode,
  fetchNodeLive,
  isNotFoundError,
  nodeCurrentSpeedQueryOptions,
  nodeOverviewQueryOptions,
  nodeAlertsQueryOptions,
  queryErrorMessage,
  queryKeys,
  resetNodeAPISecret,
  updateNode,
} from "~/api/queries";
import { markResponsePrivate } from "~/api/ssr";
import { TrafficRangePicker } from "~/components/traffic-range-picker";
import { TrafficChart } from "~/components/traffic";
import { CurrentSpeedSection } from "~/components/current-speed";
import { FiringAlertsSection } from "~/components/firing-alerts";
import {
  defaultLocalTrafficRange,
  granularityForLocalRange,
  toTrafficRangeQuery,
  type LocalDateRange,
} from "~/lib/traffic-range";
import { FALLBACK_TIME_ZONE } from "~/lib/timezone";
import {
  BrandLink,
  CopyButton,
  Dot,
  ErrorAlert,
  PageShell,
  PanelMessage,
  RailItem,
  RelativeTime,
  Section,
  TableSkeleton,
  Td,
  Teaching,
  Th,
} from "~/components/ui";
import { SetBreadcrumbTitle } from "~/components/breadcrumbs";
import { UserMenu } from "~/components/user-menu";
import { cn } from "~/lib/cn";
import { defaultDashboardSearch } from "~/lib/dashboard-search";
import { breadcrumbStaticData } from "~/lib/breadcrumb-meta";
import {
  formatBytes,
  formatBytesPerSecond,
  formatDuration,
  formatLocaleDateTime,
} from "~/lib/format";
import { useActiveTimeZone } from "~/lib/use-timezone";
import * as m from "~/paraglide/messages.js";

type Node = components["schemas"]["Node"];
type TrafficSeries = components["schemas"]["TrafficSeriesResponse"];
type NodeTrafficSummary = components["schemas"]["NodeTrafficSummaryResponse"];
type NodeLive = components["schemas"]["NodeLiveResponse"];
type NodeAPISecretReset = components["schemas"]["NodeAPISecretResetResponse"];

export const Route = createFileRoute("/nodes/$nodeId")({
  beforeLoad: ({ context }) => requireAdmin(context.auth),
  staticData: breadcrumbStaticData({
    label: () => m.node_fallback_title(),
    dynamic: true,
  }),
  loader: async ({ context, params }) => {
    markResponsePrivate();
    const tz = context.timeZone ?? FALLBACK_TIME_ZONE;
    const range = toTrafficRangeQuery(defaultLocalTrafficRange(tz), tz);
    await Promise.allSettled([
      context.queryClient.ensureQueryData(nodeOverviewQueryOptions(params.nodeId, range)),
      context.queryClient.ensureQueryData(nodeCurrentSpeedQueryOptions(params.nodeId)),
      context.queryClient.ensureQueryData(nodeAlertsQueryOptions(params.nodeId)),
    ]);
  },
  component: NodeDetailPage,
});

function NodeDetailPage() {
  const { nodeId } = Route.useParams();
  const { auth } = Route.useRouteContext();
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const tz = useActiveTimeZone();

  const [trafficRange, setTrafficRange] = useState<LocalDateRange>(() =>
    defaultLocalTrafficRange(tz)
  );
  const [deleteOpen, setDeleteOpen] = useState(false);
  const [deleteStep, setDeleteStep] = useState<1 | 2>(1);
  const [resetOpen, setResetOpen] = useState(false);
  const [resetResult, setResetResult] = useState<NodeAPISecretReset | null>(null);

  const trafficQuery = toTrafficRangeQuery(trafficRange, tz);
  const overviewQuery = useQuery(nodeOverviewQueryOptions(nodeId, trafficQuery));
  const alertsQuery = useQuery(nodeAlertsQueryOptions(nodeId));

  const node = overviewQuery.data?.node ?? null;
  const summary = overviewQuery.data?.summary ?? null;
  const series = overviewQuery.data?.series ?? null;
  const loading = overviewQuery.isPending;
  const notFound = isNotFoundError(overviewQuery.error);
  const error = overviewQuery.error && !notFound ? queryErrorMessage(overviewQuery.error) : "";
  const updatedAt = overviewQuery.dataUpdatedAt || null;

  const deleteMutation = useMutation({
    mutationFn: () => deleteNode(nodeId),
    onSuccess: () => {
      setDeleteOpen(false);
      void queryClient.invalidateQueries({ queryKey: queryKeys.dashboardBase() });
      void navigate({ to: "/", search: defaultDashboardSearch() });
    },
  });

  const deleteError = deleteMutation.error
    ? queryErrorMessage(deleteMutation.error, m.error_node_delete())
    : "";

  function handleDeleteOpenChange(open: boolean) {
    setDeleteOpen(open);
    if (!open) {
      setDeleteStep(1);
      deleteMutation.reset();
    }
  }

  function handleDeleteRequest() {
    setDeleteStep(1);
    setDeleteOpen(true);
  }

  function handleDeleteContinue() {
    setDeleteStep(2);
  }

  function handleDeleteConfirm() {
    deleteMutation.mutate();
  }

  const resetMutation = useMutation({
    mutationFn: () => resetNodeAPISecret(nodeId),
    onSuccess: (result) => {
      setResetResult(result);
      void queryClient.invalidateQueries({
        queryKey: queryKeys.nodeOverview(nodeId, trafficQuery),
      });
      void queryClient.invalidateQueries({ queryKey: queryKeys.dashboardBase() });
    },
  });

  const resetError = resetMutation.error
    ? queryErrorMessage(resetMutation.error, m.error_node_reset_api_secret())
    : "";

  function handleResetOpenChange(open: boolean) {
    setResetOpen(open);
    if (!open) {
      resetMutation.reset();
      setResetResult(null);
    }
  }

  function handleResetConfirm() {
    resetMutation.mutate();
  }

  return (
    <PageShell
      headerLeft={
        <>
          <SetBreadcrumbTitle title={node?.name} />
          <BrandLink />
        </>
      }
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

      {notFound ? (
        <Teaching
          title={m.node_not_found_title()}
          hint={m.node_not_found_hint()}
          action={
            <Button
              size="sm"
              variant="secondary"
              onPress={() => navigate({ to: "/", search: defaultDashboardSearch() })}
            >
              {m.common_back_dashboard()}
            </Button>
          }
        />
      ) : (
        <>
          <DetailRail node={node} loading={loading && !node} />

          <FiringAlertsSection alerts={alertsQuery.data?.items ?? []} />

          {node && <NodeCurrentSpeedSection nodeId={nodeId} />}

          <TrafficSection
            loading={loading && !series}
            trafficRange={trafficRange}
            onTrafficRangeChange={setTrafficRange}
            series={series}
            summary={summary}
          />

          <StreamsSection nodeId={nodeId} />

          {node && (
            <>
              <NodeManageSection nodeId={nodeId} node={node} />
              <NodeDangerSection
                deletePending={deleteMutation.isPending}
                resetPending={resetMutation.isPending}
                onDeleteRequest={handleDeleteRequest}
                onResetRequest={() => setResetOpen(true)}
              />
              <DeleteNodeModal
                isOpen={deleteOpen}
                step={deleteStep}
                name={node.name || m.node_fallback_title()}
                pending={deleteMutation.isPending}
                error={deleteError}
                onOpenChange={handleDeleteOpenChange}
                onContinue={handleDeleteContinue}
                onConfirm={handleDeleteConfirm}
              />
              <ResetAPISecretModal
                isOpen={resetOpen}
                onOpenChange={handleResetOpenChange}
                pending={resetMutation.isPending}
                error={resetMutation.isError && !resetResult ? resetError : ""}
                result={resetResult}
                onConfirm={handleResetConfirm}
              />
            </>
          )}
        </>
      )}
    </PageShell>
  );
}

function NodeCurrentSpeedSection({ nodeId }: { nodeId: string }) {
  const speedQuery = useQuery(nodeCurrentSpeedQueryOptions(nodeId));
  const speed = speedQuery.data ?? null;
  const rows = (speed?.top_users ?? []).map((u, i) => ({
    id: u.user?.id || String(i),
    label: u.user?.id ? (
      <Link
        to="/users/$userId"
        params={{ userId: u.user.id }}
        className="block max-w-[280px] truncate rounded-sm font-medium underline-offset-2 hover:text-accent hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-focus"
      >
        {u.user?.email || m.common_unknown()}
      </Link>
    ) : (
      <span className="block max-w-[280px] truncate font-medium">
        {u.user?.email || m.common_unknown()}
      </span>
    ),
    tx: u.tx ?? 0,
    rx: u.rx ?? 0,
  }));

  return (
    <CurrentSpeedSection
      hint={m.current_speed_top_users_hint()}
      nameHeader={m.current_speed_th_user()}
      total={speed?.total ?? null}
      rows={rows}
      loading={speedQuery.isPending}
      error={speedQuery.error ? queryErrorMessage(speedQuery.error) : ""}
    />
  );
}

/* ── Detail rail (config + health) ─────────────────────────────────────── */

const railValue = "min-w-0 truncate text-[13px] leading-5 text-foreground";
const railMono = cn(railValue, "font-mono tabular-nums");
const railValueRow = "flex h-5 items-center";

function DetailRail({ node, loading }: { node: Node | null; loading: boolean }) {
  if (loading) {
    return (
      <div className="overflow-hidden rounded-lg border bg-surface">
        {[4, 3, 3].map((count, row) => (
          <div
            key={row}
            className={cn(
              "grid divide-y divide-border sm:divide-x sm:divide-y-0",
              row === 0
                ? "sm:grid-cols-[minmax(0,2fr)_repeat(3,minmax(0,1fr))]"
                : "border-t border-border sm:grid-cols-3"
            )}
          >
            {Array.from({ length: count }).map((_, i) => (
              <div key={i} className="min-w-0 px-4 py-3">
                <div className="h-3 w-16 animate-pulse rounded bg-surface-secondary" />
                <div className={cn("mt-1", railValueRow)}>
                  <div className="h-3.5 w-28 animate-pulse rounded bg-surface-secondary" />
                </div>
              </div>
            ))}
          </div>
        ))}
      </div>
    );
  }

  const enabled = node?.enabled ?? false;
  const txSpeed = enabled ? (node?.current_tx_speed ?? 0) : 0;
  const rxSpeed = enabled ? (node?.current_rx_speed ?? 0) : 0;

  return (
    <div className="overflow-hidden rounded-lg border bg-surface">
      <div className="grid divide-y divide-border sm:grid-cols-[minmax(0,2fr)_repeat(3,minmax(0,1fr))] sm:divide-x sm:divide-y-0">
        <RailItem label={m.node_rail_endpoint()} valueClassName={railValueRow}>
          <div className="group/key flex min-w-0 items-center gap-1.5">
            <span className={railMono}>{node?.api_url || m.common_em_dash()}</span>
            {node?.api_url && <CopyButton value={node.api_url} label={m.common_copy_endpoint()} />}
          </div>
        </RailItem>
        <RailItem label={m.node_rail_poll_interval()} valueClassName={railValueRow}>
          <span className={railMono}>
            {node?.poll_interval ? `${node.poll_interval}s` : m.common_em_dash()}
          </span>
        </RailItem>
        <RailItem label={m.node_rail_last_poll()} valueClassName={railValueRow}>
          <span className={railValue}>
            {node?.last_polled_at ? <RelativeTime iso={node.last_polled_at} /> : m.common_em_dash()}
          </span>
        </RailItem>
        <RailItem label={m.node_rail_state()} valueClassName={railValueRow}>
          <Chip size="sm" variant="soft" color={enabled ? "success" : "default"}>
            {enabled ? m.common_active() : m.common_disabled()}
          </Chip>
        </RailItem>
      </div>
      <div className="grid divide-y divide-border border-t border-border sm:grid-cols-3 sm:divide-x sm:divide-y-0">
        <RailItem
          label={m.node_rail_online_connections()}
          hint={m.node_rail_online_connections_hint()}
          valueClassName={railValueRow}
        >
          <span className={cn(railValue, "tabular-nums")}>
            {node?.online_devices == null ? m.common_em_dash() : node.online_devices}
          </span>
        </RailItem>
        <RailItem label={m.node_rail_tx_speed()} valueClassName={railValueRow}>
          <span className={railMono}>
            <span className="text-muted">↑</span> {formatBytesPerSecond(txSpeed)}
          </span>
        </RailItem>
        <RailItem label={m.node_rail_rx_speed()} valueClassName={railValueRow}>
          <span className={railMono}>
            <span className="text-muted">↓</span> {formatBytesPerSecond(rxSpeed)}
          </span>
        </RailItem>
      </div>
      <div className="grid divide-y divide-border border-t border-border sm:grid-cols-3 sm:divide-x sm:divide-y-0">
        <RailItem
          label={m.node_rail_average_speed_1h()}
          hint={m.node_rail_average_speed_1h_hint()}
          valueClassName={railValueRow}
        >
          <span className={railMono}>
            {node?.average_speed_1h == null
              ? m.common_em_dash()
              : formatBytesPerSecond(node.average_speed_1h)}
          </span>
        </RailItem>
        <RailItem
          label={m.node_rail_peak_speed_1h()}
          hint={m.node_rail_peak_speed_1h_hint()}
          valueClassName={railValueRow}
        >
          <span className={railMono}>
            {node?.peak_speed_1h == null
              ? m.common_em_dash()
              : formatBytesPerSecond(node.peak_speed_1h)}
          </span>
        </RailItem>
        <RailItem
          label={m.node_rail_peak_speed_24h()}
          hint={m.node_rail_peak_speed_24h_hint()}
          valueClassName={railValueRow}
        >
          <span className={railMono}>
            {node?.peak_speed_24h == null
              ? m.common_em_dash()
              : formatBytesPerSecond(node.peak_speed_24h)}
          </span>
        </RailItem>
      </div>
    </div>
  );
}

/* ── Traffic details ───────────────────────────────────────────────────── */

function TrafficSection({
  loading,
  trafficRange,
  onTrafficRangeChange,
  series,
  summary,
}: {
  loading: boolean;
  trafficRange: LocalDateRange;
  onTrafficRangeChange: (range: LocalDateRange) => void;
  series: TrafficSeries | null;
  summary: NodeTrafficSummary | null;
}) {
  const points = series?.points ?? [];
  const granularity = granularityForLocalRange(trafficRange);
  const totalTx = points.reduce((sum, p) => sum + (p.tx ?? 0), 0);
  const totalRx = points.reduce((sum, p) => sum + (p.rx ?? 0), 0);
  const byUser = (summary?.by_user ?? []).slice(0, 10);

  return (
    <Section
      title={m.common_traffic()}
      meta={
        !loading ? (
          <span className="font-mono tabular-nums">
            ↑ {formatBytes(totalTx)} · ↓ {formatBytes(totalRx)}
          </span>
        ) : undefined
      }
      action={<TrafficRangePicker value={trafficRange} onChange={onTrafficRangeChange} />}
    >
      <div className="p-3 sm:p-4">
        {loading ? (
          <div className="h-[220px] animate-pulse rounded bg-surface-secondary" />
        ) : points.length === 0 ? (
          <div className="grid h-[220px] place-items-center text-[13px] text-muted">
            {m.common_no_traffic_in_window()}
          </div>
        ) : (
          <TrafficChart points={points} granularity={granularity} idPrefix="node-traffic" />
        )}
      </div>

      {!loading && byUser.length > 0 && (
        <div className="overflow-x-auto border-t border-border">
          <table className="w-full border-collapse text-[13px]">
            <thead>
              <tr className="border-b border-border bg-surface-secondary text-left">
                <Th>{m.node_traffic_top_users()}</Th>
                <Th className="text-right">{m.common_th_tx()}</Th>
                <Th className="text-right">{m.common_th_rx()}</Th>
                <Th className="text-right">{m.common_th_total()}</Th>
              </tr>
            </thead>
            <tbody className="divide-y divide-separator">
              {byUser.map((u, i) => (
                <tr
                  key={u.user?.id || i}
                  className="transition-colors duration-150 hover:bg-surface-secondary"
                >
                  <Td>
                    {u.user?.id ? (
                      <Link
                        to="/users/$userId"
                        params={{ userId: u.user.id }}
                        className="block max-w-[280px] truncate rounded-sm font-medium underline-offset-2 hover:text-accent hover:underline focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-focus"
                      >
                        {u.user?.email || m.common_unknown()}
                      </Link>
                    ) : (
                      <span className="block max-w-[280px] truncate font-medium">
                        {u.user?.email || m.common_unknown()}
                      </span>
                    )}
                  </Td>
                  <Td className="whitespace-nowrap text-right font-mono text-xs tabular-nums">
                    <span className="text-muted">↑</span> {formatBytes(u.tx ?? 0)}
                  </Td>
                  <Td className="whitespace-nowrap text-right font-mono text-xs tabular-nums">
                    <span className="text-muted">↓</span> {formatBytes(u.rx ?? 0)}
                  </Td>
                  <Td className="whitespace-nowrap text-right font-mono text-xs tabular-nums text-muted">
                    {formatBytes((u.tx ?? 0) + (u.rx ?? 0))}
                  </Td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </Section>
  );
}

/* ── Manage node ───────────────────────────────────────────────────────── */

const NODE_NAME_MAX_LENGTH = 128;

function validateNodeName(value: string) {
  const name = value.trim();
  if (!name) return m.nodes_add_name_required();
  if (name.length > NODE_NAME_MAX_LENGTH) return m.nodes_add_name_too_long();
  return undefined;
}

function NodeManageSection({ nodeId, node }: { nodeId: string; node: Node }) {
  const queryClient = useQueryClient();
  const [disableOpen, setDisableOpen] = useState(false);
  const name = node.name ?? "";
  const enabled = node.enabled ?? false;

  const updateMutation = useMutation({
    mutationFn: (body: { name?: string; enabled?: boolean }) => updateNode(nodeId, body),
    onSuccess: (_, body) => {
      if (body.enabled === false) setDisableOpen(false);
      void queryClient.invalidateQueries({ queryKey: [...queryKeys.all, "nodes", nodeId] });
      void queryClient.invalidateQueries({ queryKey: queryKeys.dashboardBase() });
    },
  });

  const form = useForm({
    defaultValues: { name },
    onSubmit: async ({ value }) => {
      try {
        await updateMutation.mutateAsync({ name: value.name.trim() });
      } catch {
        // The mutation owns rendering the submission error.
      }
    },
  });

  useEffect(() => {
    form.reset({ name });
  }, [form, name]);

  const error = updateMutation.error
    ? queryErrorMessage(updateMutation.error, m.error_node_update_network())
    : "";
  const statusPending = updateMutation.isPending && updateMutation.variables?.enabled !== undefined;
  const namePending = updateMutation.isPending && updateMutation.variables?.name !== undefined;

  function handleDisableOpenChange(open: boolean) {
    setDisableOpen(open);
    if (!open) updateMutation.reset();
  }

  return (
    <Section title={m.node_manage_title()}>
      <ErrorAlert message={disableOpen ? "" : error} className="m-3 mb-0" />
      <div className="flex flex-col gap-4 p-4">
        <ActionRow
          label={m.nodes_add_name_label()}
          description={m.node_manage_name_desc()}
          action={
            <form
              onSubmit={(e) => {
                e.preventDefault();
                e.stopPropagation();
                void form.handleSubmit();
              }}
              className="flex items-center gap-2"
              noValidate
              autoComplete="off"
            >
              <form.Field
                name="name"
                validators={{ onChange: ({ value }) => validateNodeName(value) }}
              >
                {(field) => (
                  <TextField
                    name="name"
                    aria-label={m.nodes_add_name_label()}
                    value={field.state.value}
                    onChange={field.handleChange}
                    onBlur={field.handleBlur}
                    isInvalid={field.state.meta.errors.length > 0}
                    className="w-full sm:w-56"
                  >
                    <Input
                      placeholder={m.nodes_add_name_placeholder()}
                      autoComplete="off"
                      data-1p-ignore
                      data-lpignore="true"
                      data-form-type="other"
                    />
                    <FieldError>{field.state.meta.errors.join(", ")}</FieldError>
                  </TextField>
                )}
              </form.Field>
              <form.Subscribe selector={(state) => [state.values.name, state.canSubmit] as const}>
                {([draft, canSubmit]) => (
                  <Button
                    type="submit"
                    size="sm"
                    variant="primary"
                    isPending={namePending}
                    isDisabled={!canSubmit || draft.trim() === name || updateMutation.isPending}
                  >
                    {namePending ? m.node_manage_saving() : m.node_manage_save()}
                  </Button>
                )}
              </form.Subscribe>
            </form>
          }
        />

        <div className="h-px bg-separator" />

        <ActionRow
          label={m.node_manage_status_label()}
          description={
            enabled ? m.node_manage_status_enabled_desc() : m.node_manage_status_disabled_desc()
          }
          action={
            <Button
              size="sm"
              variant={enabled ? "danger-soft" : "primary"}
              isPending={statusPending && !disableOpen}
              isDisabled={updateMutation.isPending}
              onPress={() => {
                if (enabled) {
                  updateMutation.reset();
                  setDisableOpen(true);
                } else {
                  updateMutation.mutate({ enabled: true });
                }
              }}
            >
              {enabled ? m.node_manage_disable() : m.node_manage_enable()}
            </Button>
          }
        />
      </div>

      <DisableNodeModal
        isOpen={disableOpen}
        name={name || m.node_fallback_title()}
        pending={statusPending}
        error={disableOpen ? error : ""}
        onOpenChange={handleDisableOpenChange}
        onConfirm={() => updateMutation.mutate({ enabled: false })}
      />
    </Section>
  );
}

function DisableNodeModal({
  isOpen,
  name,
  pending,
  error,
  onOpenChange,
  onConfirm,
}: {
  isOpen: boolean;
  name: string;
  pending: boolean;
  error: string;
  onOpenChange: (open: boolean) => void;
  onConfirm: () => void;
}) {
  return (
    <Modal.Backdrop isOpen={isOpen} onOpenChange={onOpenChange}>
      <Modal.Container size="sm" placement="auto">
        <Modal.Dialog>
          <Modal.CloseTrigger />
          <Modal.Header>
            <Modal.Heading>{m.node_disable_confirm_title()}</Modal.Heading>
            <p className="mt-1.5 text-sm leading-5 text-muted">
              {m.node_disable_confirm_body({ name })}
            </p>
          </Modal.Header>
          {error && (
            <Modal.Body>
              <p className="text-[13px] text-danger" role="alert">
                {error}
              </p>
            </Modal.Body>
          )}
          <Modal.Footer>
            <Button size="sm" variant="secondary" onPress={() => onOpenChange(false)}>
              {m.common_cancel()}
            </Button>
            <Button
              size="sm"
              variant="primary"
              isPending={pending}
              onPress={onConfirm}
              className="bg-danger text-danger-foreground hover:opacity-90"
            >
              {m.node_manage_disable()}
            </Button>
          </Modal.Footer>
        </Modal.Dialog>
      </Modal.Container>
    </Modal.Backdrop>
  );
}

/* ── Danger zone ───────────────────────────────────────────────────────── */

function ActionRow({
  label,
  description,
  action,
}: {
  label: string;
  description: string;
  action: ReactNode;
}) {
  return (
    <div className="flex flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
      <div className="min-w-0">
        <p className="text-[13px] font-medium text-foreground">{label}</p>
        <p className="text-xs leading-5 text-muted">{description}</p>
      </div>
      <div className="shrink-0">{action}</div>
    </div>
  );
}

function NodeDangerSection({
  deletePending,
  resetPending,
  onDeleteRequest,
  onResetRequest,
}: {
  deletePending: boolean;
  resetPending: boolean;
  onDeleteRequest: () => void;
  onResetRequest: () => void;
}) {
  return (
    <Section title={m.node_danger_section_title()}>
      <div className="flex flex-col gap-4 p-4">
        <ActionRow
          label={m.node_delete_title()}
          description={m.node_delete_hint()}
          action={
            <Button
              size="sm"
              variant="danger-soft"
              isDisabled={deletePending}
              onPress={onDeleteRequest}
            >
              {deletePending ? m.common_deleting() : m.common_delete()}
            </Button>
          }
        />
        <div className="h-px bg-separator" />
        <ActionRow
          label={m.node_reset_api_secret_title()}
          description={m.node_reset_api_secret_desc()}
          action={
            <Button
              size="sm"
              variant="secondary"
              isDisabled={resetPending}
              onPress={onResetRequest}
            >
              {resetPending ? m.user_manage_reset_submitting() : m.node_reset_api_secret_button()}
            </Button>
          }
        />
      </div>
    </Section>
  );
}

function ResetAPISecretModal({
  isOpen,
  onOpenChange,
  pending,
  error,
  result,
  onConfirm,
}: {
  isOpen: boolean;
  onOpenChange: (open: boolean) => void;
  pending: boolean;
  error: string;
  result: NodeAPISecretReset | null;
  onConfirm: () => void;
}) {
  return (
    <Modal.Backdrop isOpen={isOpen} onOpenChange={onOpenChange}>
      <Modal.Container size="sm" placement="auto">
        <Modal.Dialog>
          <Modal.CloseTrigger />
          <Modal.Header>
            <Modal.Heading>{m.node_reset_api_secret_confirm_title()}</Modal.Heading>
            <p className="mt-1.5 text-sm leading-5 text-muted">
              {m.node_reset_api_secret_confirm_body()}
            </p>
          </Modal.Header>
          <Modal.Body>
            {error && (
              <p className="text-[13px] text-danger" role="alert">
                {error}
              </p>
            )}

            {result?.api_secret && (
              <div className="rounded-lg border bg-surface-secondary p-3">
                <div className="flex items-center gap-2 text-[13px]">
                  <Dot tone="ok" />
                  <span className="font-medium">{m.node_reset_api_secret_done()}</span>
                </div>
                <p className="mt-1 text-xs text-muted">{m.node_reset_api_secret_new_hint()}</p>
                <div className="group/key mt-2 flex items-center gap-1.5">
                  <span className="min-w-0 truncate font-mono text-[12px] text-muted">
                    {result.api_secret}
                  </span>
                  <CopyButton value={result.api_secret} label={m.nodes_add_copy_api_secret()} />
                </div>
              </div>
            )}
          </Modal.Body>
          <Modal.Footer>
            <Button size="sm" variant="secondary" onPress={() => onOpenChange(false)}>
              {result ? m.common_sure() : m.user_manage_reset_cancel()}
            </Button>
            {!result && (
              <Button size="sm" variant="primary" isPending={pending} onPress={onConfirm}>
                {pending ? m.user_manage_reset_submitting() : m.node_reset_api_secret_button()}
              </Button>
            )}
          </Modal.Footer>
        </Modal.Dialog>
      </Modal.Container>
    </Modal.Backdrop>
  );
}

/* ── Delete node ───────────────────────────────────────────────────────── */

function DeleteNodeModal({
  isOpen,
  step,
  name,
  pending,
  error,
  onOpenChange,
  onContinue,
  onConfirm,
}: {
  isOpen: boolean;
  step: 1 | 2;
  name: string;
  pending: boolean;
  error: string;
  onOpenChange: (open: boolean) => void;
  onContinue: () => void;
  onConfirm: () => void;
}) {
  const title = step === 1 ? m.node_delete_title() : m.node_delete_confirm_title();
  const body = step === 1 ? m.node_delete_confirm({ name }) : m.node_delete_confirm_body({ name });

  return (
    <Modal.Backdrop isOpen={isOpen} onOpenChange={onOpenChange}>
      <Modal.Container size="sm" placement="auto">
        <Modal.Dialog>
          <Modal.CloseTrigger />
          <Modal.Header>
            <Modal.Heading>{title}</Modal.Heading>
            <p className="mt-1.5 text-sm leading-5 text-muted">{body}</p>
          </Modal.Header>
          {step === 2 && error ? (
            <Modal.Body>
              <p className="text-[13px] text-danger" role="alert">
                {error}
              </p>
            </Modal.Body>
          ) : null}
          <Modal.Footer>
            <Button size="sm" variant="secondary" onPress={() => onOpenChange(false)}>
              {m.common_cancel()}
            </Button>
            {step === 1 ? (
              <Button size="sm" variant="primary" onPress={onContinue}>
                {m.node_delete_continue()}
              </Button>
            ) : (
              <Button
                size="sm"
                variant="primary"
                isPending={pending}
                onPress={onConfirm}
                className="bg-danger text-danger-foreground hover:opacity-90"
              >
                {pending ? m.common_deleting() : m.common_delete()}
              </Button>
            )}
          </Modal.Footer>
        </Modal.Dialog>
      </Modal.Container>
    </Modal.Backdrop>
  );
}

/* ── Streams dump (on demand) ──────────────────────────────────────────── */

function StreamsSection({ nodeId }: { nodeId: string }) {
  const tz = useActiveTimeZone();
  const liveQuery = useQuery({
    queryKey: queryKeys.nodeLive(nodeId),
    queryFn: () => fetchNodeLive(nodeId),
    enabled: false,
  });

  const live = liveQuery.data ?? null;
  const loading = liveQuery.isFetching;
  const fetchedAt = liveQuery.dataUpdatedAt || null;
  const reqError = liveQuery.error
    ? queryErrorMessage(liveQuery.error, m.error_streams_network())
    : "";
  const byUser = live?.by_user ?? [];
  const topDomains = (live?.top_domains ?? []).slice(0, 12);
  const byConnection = live?.by_connection ?? [];

  return (
    <Section
      title={m.common_live_streams()}
      meta={
        live && !live.error ? (
          <span className="font-mono tabular-nums">
            {m.node_live_meta({ streams: live.active_streams ?? 0 })}
          </span>
        ) : undefined
      }
      action={
        <div className="flex items-center gap-2.5">
          {fetchedAt !== null && (
            <span
              className="hidden text-xs tabular-nums text-muted sm:inline"
              title={formatLocaleDateTime(fetchedAt, undefined, tz)}
            >
              <RelativeTime ms={fetchedAt} />
            </span>
          )}
          <Button
            size="sm"
            variant="secondary"
            onPress={() => {
              void liveQuery.refetch();
            }}
            isPending={loading}
          >
            {fetchedAt === null ? m.common_fetch_streams() : m.common_refresh()}
          </Button>
        </div>
      }
    >
      {reqError ? (
        <PanelMessage>{reqError}</PanelMessage>
      ) : loading && !live ? (
        <TableSkeleton />
      ) : live?.error ? (
        <div className="px-4 py-3 text-[13px] text-danger" title={live.error}>
          {live.error}
        </div>
      ) : !live ? (
        <Teaching title={m.common_no_snapshot_title()} hint={m.node_live_empty_snapshot_hint()} />
      ) : byUser.length === 0 ? (
        <Teaching title={m.common_no_active_streams_title()} hint={m.node_live_no_streams_hint()} />
      ) : (
        <div className="flex flex-col">
          {byUser.map((u, i) => (
            <UserStreams key={u.user?.id || `unknown-${i}`} group={u} />
          ))}

          {topDomains.length > 0 && <TopDomainsTable rows={topDomains} />}
          {byConnection.length > 0 && <ByConnectionTable rows={byConnection} />}
        </div>
      )}
    </Section>
  );
}

function UserStreams({ group }: { group: NonNullable<NodeLive["by_user"]>[number] }) {
  const streams = group.streams ?? [];
  return (
    <div className="border-t border-border first:border-t-0">
      <div className="flex items-center justify-between gap-3 bg-surface-secondary px-3 py-1.5">
        <div className="flex min-w-0 items-center gap-2">
          <Dot tone="ok" />
          <span className="truncate text-xs font-medium">
            {group.user?.email || m.common_unknown()}
          </span>
        </div>
        <span className="shrink-0 font-mono text-xs tabular-nums text-muted">
          {m.node_live_user_meta({ count: streams.length })}
        </span>
      </div>
      <div className="overflow-x-auto">
        <table className="w-full border-collapse text-[13px]">
          <thead>
            <tr className="border-b border-separator text-left">
              <Th>{m.common_th_target()}</Th>
              <Th>{m.common_th_state()}</Th>
              <Th className="text-right">{m.common_th_tx()}</Th>
              <Th className="text-right">{m.common_th_rx()}</Th>
              <Th className="text-right">{m.common_th_lifetime()}</Th>
              <Th className="text-right">{m.common_th_idle()}</Th>
            </tr>
          </thead>
          <tbody className="divide-y divide-separator">
            {streams.map((s, i) => {
              const target = s.hooked_req_addr || s.req_addr || m.common_em_dash();
              return (
                <tr
                  key={`${s.connection}-${s.stream}-${i}`}
                  className="transition-colors duration-150 hover:bg-surface-secondary"
                >
                  <Td>
                    <span
                      className="block max-w-[320px] truncate font-mono text-xs text-foreground"
                      title={target}
                    >
                      {target}
                    </span>
                  </Td>
                  <Td className="whitespace-nowrap font-mono text-xs text-muted">
                    {s.state || m.common_em_dash()}
                  </Td>
                  <Td className="whitespace-nowrap text-right font-mono text-xs tabular-nums">
                    {formatBytes(s.tx ?? 0)}
                  </Td>
                  <Td className="whitespace-nowrap text-right font-mono text-xs tabular-nums">
                    {formatBytes(s.rx ?? 0)}
                  </Td>
                  <Td className="whitespace-nowrap text-right font-mono text-xs tabular-nums text-muted">
                    {formatDuration(s.lifetime_sec ?? -1)}
                  </Td>
                  <Td className="whitespace-nowrap text-right font-mono text-xs tabular-nums text-muted">
                    {formatDuration(s.idle_sec ?? -1)}
                  </Td>
                </tr>
              );
            })}
          </tbody>
        </table>
      </div>
    </div>
  );
}

function TopDomainsTable({ rows }: { rows: NonNullable<NodeLive["top_domains"]> }) {
  return (
    <div className="bg-surface">
      <div className="overflow-x-auto">
        <table className="w-full border-collapse text-[13px]">
          <thead>
            <tr className="border-y border-border bg-surface-secondary text-left">
              <Th>{m.common_top_domains()}</Th>
              <Th>{m.common_th_asn()}</Th>
              <Th>{m.common_th_country()}</Th>
              <Th className="text-right">{m.common_th_streams()}</Th>
              <Th className="text-right">{m.common_th_total()}</Th>
            </tr>
          </thead>
          <tbody className="divide-y divide-separator">
            {rows.map((d, i) => {
              const domain = d.domain || m.common_em_dash();
              const meta = d.ip_meta;
              const countryTitle = meta?.country_name || meta?.country_code || "";
              return (
                <tr key={(d.domain || "") + i} className="hover:bg-surface-secondary">
                  <Td>
                    {meta?.ipinfo_url ? (
                      <a
                        href={meta.ipinfo_url}
                        target="_blank"
                        rel="noreferrer"
                        className="block max-w-[260px] truncate font-mono text-xs text-foreground underline decoration-border underline-offset-2 transition-colors duration-150 hover:text-accent"
                        title={m.common_ipinfo_open({ target: meta.ip || domain })}
                      >
                        {domain}
                      </a>
                    ) : (
                      <span
                        className="block max-w-[260px] truncate font-mono text-xs"
                        title={domain}
                      >
                        {domain}
                      </span>
                    )}
                  </Td>
                  <Td className="whitespace-nowrap font-mono text-xs text-muted">
                    {meta?.asn || m.common_em_dash()}
                  </Td>
                  <Td className="whitespace-nowrap text-xs text-muted">
                    {meta?.country_code ? (
                      <span title={countryTitle}>
                        <span className="font-mono text-foreground">{meta.country_code}</span>
                        {meta.country_name && (
                          <span className="ml-1 hidden max-w-[140px] truncate align-bottom sm:inline-block">
                            {meta.country_name}
                          </span>
                        )}
                      </span>
                    ) : (
                      m.common_em_dash()
                    )}
                  </Td>
                  <Td className="text-right font-mono text-xs tabular-nums text-muted">
                    {d.streams ?? 0}
                  </Td>
                  <Td className="whitespace-nowrap text-right font-mono text-xs tabular-nums">
                    {formatBytes((d.tx ?? 0) + (d.rx ?? 0))}
                  </Td>
                </tr>
              );
            })}
          </tbody>
        </table>
      </div>
    </div>
  );
}

function ByConnectionTable({ rows }: { rows: NonNullable<NodeLive["by_connection"]> }) {
  return (
    <div className="bg-surface">
      <div className="overflow-x-auto">
        <table className="w-full border-collapse text-[13px]">
          <thead>
            <tr className="border-y border-border bg-surface-secondary text-left">
              <Th>{m.common_th_connection()}</Th>
              <Th>{m.common_th_top_domain()}</Th>
              <Th className="text-right">{m.common_th_streams()}</Th>
              <Th className="text-right">{m.common_th_total()}</Th>
            </tr>
          </thead>
          <tbody className="divide-y divide-separator">
            {rows.map((c, i) => (
              <tr key={`${c.connection}-${i}`} className="hover:bg-surface-secondary">
                <Td className="whitespace-nowrap font-mono text-xs tabular-nums text-muted">
                  #{c.connection ?? 0}
                </Td>
                <Td>
                  <span
                    className="block max-w-[200px] truncate font-mono text-xs"
                    title={c.top_domain || ""}
                  >
                    {c.top_domain || m.common_em_dash()}
                  </span>
                </Td>
                <Td className="text-right font-mono text-xs tabular-nums text-muted">
                  {c.stream_count ?? 0}
                </Td>
                <Td className="whitespace-nowrap text-right font-mono text-xs tabular-nums">
                  {formatBytes((c.tx ?? 0) + (c.rx ?? 0))}
                </Td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}
