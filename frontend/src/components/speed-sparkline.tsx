import { useId, useMemo } from "react";
import { SPEED_HISTORY_WINDOW_MS, type SpeedSample } from "~/lib/use-speed-history";
import { cn } from "~/lib/cn";

const VIEW_WIDTH = 120;
const VIEW_HEIGHT = 56;
const X_LEFT = 4;
const X_RIGHT = 106;
const Y_TOP = 10;
const Y_BOTTOM = 46;
const SINGLE_POINT_STUB = 5;
const MIN_SCALE_BPS = 1024;
const HEADROOM_FACTOR = 1.1;

type Point = { x: number; y: number };

function roundCoord(value: number): string {
  return value.toFixed(2);
}

function projectSeries(
  samples: readonly SpeedSample[],
  windowEnd: number,
  windowMs: number,
  maxSpeed: number,
  selector: (sample: SpeedSample) => number
): Point[] {
  const windowStart = windowEnd - windowMs;
  const xSpan = X_RIGHT - X_LEFT;
  const ySpan = Y_BOTTOM - Y_TOP;

  if (samples.length === 1) {
    const only = samples[0];
    if (!only) return [];
    const ratio = Math.min(1, Math.max(0, selector(only) / maxSpeed));
    const y = Y_BOTTOM - ratio * ySpan;
    return [
      { x: X_RIGHT - SINGLE_POINT_STUB, y },
      { x: X_RIGHT, y },
    ];
  }

  return samples.map((sample) => {
    const xRatio = (sample.at - windowStart) / windowMs;
    const yRatio = Math.min(1, Math.max(0, selector(sample) / maxSpeed));
    return {
      x: X_LEFT + xRatio * xSpan,
      y: Y_BOTTOM - yRatio * ySpan,
    };
  });
}

// Compute Fritsch-Carlson monotone tangents so curves stay smooth without overshooting zero.
function monotoneTangents(points: readonly Point[]): number[] {
  const n = points.length;
  const slopes: number[] = [];
  for (let i = 0; i < n - 1; i++) {
    const p0 = points[i];
    const p1 = points[i + 1];
    const dx = p0 && p1 ? p1.x - p0.x : 0;
    slopes.push(p0 && p1 && dx > 0 ? (p1.y - p0.y) / dx : 0);
  }

  const tangents = new Array<number>(n).fill(0);
  tangents[0] = slopes[0] ?? 0;
  tangents[n - 1] = slopes[n - 2] ?? 0;

  for (let i = 1; i < n - 1; i++) {
    const prev = slopes[i - 1] ?? 0;
    const next = slopes[i] ?? 0;
    tangents[i] = prev * next <= 0 ? 0 : (prev + next) / 2;
  }

  for (let i = 0; i < n - 1; i++) {
    const slope = slopes[i] ?? 0;
    if (slope === 0) {
      tangents[i] = 0;
      tangents[i + 1] = 0;
      continue;
    }
    const alpha = (tangents[i] ?? 0) / slope;
    const beta = (tangents[i + 1] ?? 0) / slope;
    const norm = Math.hypot(alpha, beta);
    if (norm > 3) {
      const scale = 3 / norm;
      tangents[i] = scale * alpha * slope;
      tangents[i + 1] = scale * beta * slope;
    }
  }

  return tangents;
}

function buildLinePath(points: readonly Point[]): string {
  const first = points[0];
  if (!first) return "";
  if (points.length === 1) {
    return `M ${roundCoord(first.x)} ${roundCoord(first.y)}`;
  }
  const second = points[1];
  if (points.length === 2 && second) {
    return `M ${roundCoord(first.x)} ${roundCoord(first.y)} L ${roundCoord(second.x)} ${roundCoord(second.y)}`;
  }

  const tangents = monotoneTangents(points);
  const segments = [`M ${roundCoord(first.x)} ${roundCoord(first.y)}`];
  for (let i = 0; i < points.length - 1; i++) {
    const p0 = points[i];
    const p1 = points[i + 1];
    if (!p0 || !p1) continue;
    const dx = (p1.x - p0.x) / 3;
    const cp1x = p0.x + dx;
    const cp1y = p0.y + (tangents[i] ?? 0) * dx;
    const cp2x = p1.x - dx;
    const cp2y = p1.y - (tangents[i + 1] ?? 0) * dx;
    segments.push(
      `C ${roundCoord(cp1x)} ${roundCoord(cp1y)}, ${roundCoord(cp2x)} ${roundCoord(cp2y)}, ${roundCoord(p1.x)} ${roundCoord(p1.y)}`
    );
  }
  return segments.join(" ");
}

function buildAreaPath(points: readonly Point[], linePath: string): string {
  const first = points[0];
  const last = points[points.length - 1];
  if (points.length < 2 || !linePath || !first || !last) return "";
  return `${linePath} L ${roundCoord(last.x)} ${VIEW_HEIGHT} L ${roundCoord(first.x)} ${VIEW_HEIGHT} Z`;
}

export function SpeedSparkline({
  samples,
  windowMs = SPEED_HISTORY_WINDOW_MS,
  className,
}: {
  samples: readonly SpeedSample[];
  windowMs?: number;
  className?: string;
}) {
  const gradientId = useId();
  const geometry = useMemo(() => {
    const latest = samples[samples.length - 1];
    if (!latest) return null;
    let peak = 0;
    for (const sample of samples) {
      if (sample.rx > peak) peak = sample.rx;
      if (sample.tx > peak) peak = sample.tx;
    }
    const maxSpeed = Math.max(MIN_SCALE_BPS, peak * HEADROOM_FACTOR);
    const rxPoints = projectSeries(samples, latest.at, windowMs, maxSpeed, (s) => s.rx);
    const txPoints = projectSeries(samples, latest.at, windowMs, maxSpeed, (s) => s.tx);
    const rxLine = buildLinePath(rxPoints);
    const rxArea = buildAreaPath(rxPoints, rxLine);
    const txLine = buildLinePath(txPoints);
    return { rxArea, rxLine, txLine };
  }, [samples, windowMs]);

  if (!geometry) return null;

  return (
    <div
      aria-hidden
      className={cn("sparkline-fade-mask pointer-events-none select-none", className)}
    >
      <svg
        viewBox={`0 0 ${VIEW_WIDTH} ${VIEW_HEIGHT}`}
        preserveAspectRatio="none"
        className="block size-full"
      >
        <defs>
          <linearGradient id={gradientId} x1="0" y1="0" x2="0" y2="1">
            <stop offset="0%" stopColor="var(--accent)" stopOpacity={0.22} />
            <stop offset="100%" stopColor="var(--accent)" stopOpacity={0} />
          </linearGradient>
        </defs>
        <line
          x1={0}
          x2={VIEW_WIDTH}
          y1={Y_BOTTOM}
          y2={Y_BOTTOM}
          stroke="var(--border)"
          strokeWidth={1}
          strokeOpacity={0.7}
          vectorEffect="non-scaling-stroke"
        />
        {geometry.rxArea ? <path d={geometry.rxArea} fill={`url(#${gradientId})`} /> : null}
        <path
          d={geometry.txLine}
          fill="none"
          stroke="var(--muted)"
          strokeWidth={1.25}
          strokeDasharray="3 2.5"
          strokeLinecap="round"
          strokeOpacity={0.8}
          vectorEffect="non-scaling-stroke"
        />
        <path
          d={geometry.rxLine}
          fill="none"
          stroke="var(--accent)"
          strokeWidth={1.5}
          strokeLinecap="round"
          vectorEffect="non-scaling-stroke"
        />
      </svg>
    </div>
  );
}
