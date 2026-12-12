import { useMemo } from "react";
import {
  Area,
  AreaChart,
  CartesianGrid,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from "recharts";
import { formatBytes } from "~/lib/format";
import { intlLocale } from "~/lib/locale";
import type { Granularity } from "~/lib/traffic-range";
import { useActiveTimeZone } from "~/lib/use-timezone";
import * as m from "~/paraglide/messages.js";

export type { Granularity };

export type TrafficPoint = {
  bucket?: string;
  rx?: number;
  tx?: number;
};

const CHART_MARGIN = { top: 8, right: 8, left: 0, bottom: 0 };
const X_AXIS_TICK = { fontSize: 11, fill: "var(--muted)" };
const X_AXIS_LINE = { stroke: "var(--border)" };
const TOOLTIP_CURSOR = { stroke: "var(--border)", strokeWidth: 1 };
const RX_ACTIVE_DOT = { r: 3, fill: "var(--accent)", stroke: "var(--surface)" };
const TX_ACTIVE_DOT = { r: 3, fill: "var(--muted)", stroke: "var(--surface)" };

const bucketFormatters = new Map<string, Intl.DateTimeFormat>();

function getBucketFormatter(locale: string, granularity: Granularity, tz: string) {
  const key = `${locale}|${granularity}|${tz}`;
  let formatter = bucketFormatters.get(key);
  if (!formatter) {
    formatter = new Intl.DateTimeFormat(
      locale,
      granularity === "hourly"
        ? { hour: "2-digit", minute: "2-digit", timeZone: tz }
        : { month: "numeric", day: "numeric", timeZone: tz }
    );
    bucketFormatters.set(key, formatter);
  }
  return formatter;
}

export function TrafficChart({
  points,
  granularity,
  idPrefix,
}: {
  points: TrafficPoint[];
  granularity: Granularity;
  idPrefix: string;
}) {
  const tz = useActiveTimeZone();
  const locale = intlLocale();
  const data = useMemo(() => {
    const formatter = getBucketFormatter(locale, granularity, tz);
    return points.map((p) => ({
      label: bucketLabel(p.bucket ?? "", formatter),
      rx: p.rx ?? 0,
      tx: p.tx ?? 0,
    }));
  }, [points, locale, granularity, tz]);
  const rxFill = `${idPrefix}-rx-fill`;
  const txFill = `${idPrefix}-tx-fill`;

  return (
    <ResponsiveContainer width="100%" height={220}>
      <AreaChart data={data} margin={CHART_MARGIN}>
        <defs>
          <linearGradient id={rxFill} x1="0" y1="0" x2="0" y2="1">
            <stop offset="0%" stopColor="var(--accent)" stopOpacity={0.35} />
            <stop offset="100%" stopColor="var(--accent)" stopOpacity={0.04} />
          </linearGradient>
          <linearGradient id={txFill} x1="0" y1="0" x2="0" y2="1">
            <stop offset="0%" stopColor="var(--muted)" stopOpacity={0.28} />
            <stop offset="100%" stopColor="var(--muted)" stopOpacity={0.03} />
          </linearGradient>
        </defs>
        <CartesianGrid stroke="var(--separator)" vertical={false} />
        <XAxis
          dataKey="label"
          tick={X_AXIS_TICK}
          tickLine={false}
          axisLine={X_AXIS_LINE}
          minTickGap={28}
          interval="preserveStartEnd"
        />
        <YAxis tick={<YAxisTick />} tickLine={false} axisLine={false} width={68} />
        <Tooltip content={<ChartTooltip />} cursor={TOOLTIP_CURSOR} />
        <Area
          type="monotone"
          dataKey="rx"
          name={m.common_th_rx()}
          stackId="t"
          stroke="var(--accent)"
          strokeWidth={1.5}
          fill={`url(#${rxFill})`}
          activeDot={RX_ACTIVE_DOT}
          animationDuration={250}
        />
        <Area
          type="monotone"
          dataKey="tx"
          name={m.common_th_tx()}
          stackId="t"
          stroke="var(--muted)"
          strokeWidth={1.5}
          fill={`url(#${txFill})`}
          activeDot={TX_ACTIVE_DOT}
          animationDuration={250}
        />
      </AreaChart>
    </ResponsiveContainer>
  );
}

type TooltipPayload = { dataKey?: string | number; value?: number };

type AxisTickProps = {
  x?: number;
  y?: number;
  payload?: {
    value?: number | string;
  };
};

function YAxisTick({ x = 0, y = 0, payload }: AxisTickProps) {
  const raw = payload?.value;
  const numeric = typeof raw === "number" ? raw : Number(raw);
  const label = Number.isFinite(numeric) ? formatBytes(numeric) : String(raw ?? "");

  return (
    <text
      x={x}
      y={y}
      dy={4}
      textAnchor="end"
      fill="var(--muted)"
      fontSize={11}
      className="font-mono tabular-nums"
    >
      {label}
    </text>
  );
}

function ChartTooltip({
  active,
  payload,
  label,
}: {
  active?: boolean;
  payload?: TooltipPayload[];
  label?: string;
}) {
  if (!active || !payload?.length) return null;
  const rx = payload.find((p) => p.dataKey === "rx")?.value ?? 0;
  const tx = payload.find((p) => p.dataKey === "tx")?.value ?? 0;
  return (
    <div className="rounded-lg border bg-surface px-2.5 py-1.5 text-xs shadow-sm">
      <div className="mb-1 font-medium text-foreground">{label}</div>
      <div className="flex flex-col gap-0.5 font-mono tabular-nums text-muted">
        <span>
          <span className="text-accent">↓</span> {formatBytes(rx)}
        </span>
        <span>↑ {formatBytes(tx)}</span>
        <span className="text-foreground">Σ {formatBytes(rx + tx)}</span>
      </div>
    </div>
  );
}

function bucketLabel(bucket: string, formatter: Intl.DateTimeFormat): string {
  const ms = Date.parse(bucket.replace(" ", "T"));
  return Number.isNaN(ms) ? bucket : formatter.format(ms);
}
