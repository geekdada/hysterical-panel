import { useEffect, useSyncExternalStore } from "react";

export const SPEED_HISTORY_WINDOW_MS = 10 * 60 * 1000;
const MAX_STORED_SAMPLES = 200;

export type SpeedSample = {
  at: number;
  rx: number;
  tx: number;
};

const EMPTY_SAMPLES: readonly SpeedSample[] = [];
const listeners = new Set<() => void>();
let storedSamples: SpeedSample[] = [];
let lastRecordedAt = 0;

function subscribe(listener: () => void): () => void {
  listeners.add(listener);
  return () => {
    listeners.delete(listener);
  };
}

function getSnapshot(): readonly SpeedSample[] {
  return storedSamples;
}

function getServerSnapshot(): readonly SpeedSample[] {
  return EMPTY_SAMPLES;
}

function pruneSamples(samples: SpeedSample[], windowStart: number): SpeedSample[] {
  let firstInside = samples.findIndex((sample) => sample.at >= windowStart);
  if (firstInside === -1) {
    return samples.slice(-1);
  }
  // Keep one anchor sample before the window start so curves exit smoothly off the left edge.
  const keepFrom = Math.max(0, firstInside - 1);
  const sliced = keepFrom > 0 ? samples.slice(keepFrom) : samples;
  return sliced.length > MAX_STORED_SAMPLES ? sliced.slice(-MAX_STORED_SAMPLES) : sliced;
}

function appendSample(sample: SpeedSample) {
  if (sample.at <= lastRecordedAt) return;
  lastRecordedAt = sample.at;
  const windowStart = sample.at - SPEED_HISTORY_WINDOW_MS;
  storedSamples = pruneSamples([...storedSamples, sample], windowStart);
  for (const listener of listeners) listener();
}

/**
 * In-memory 10-minute sliding window of fleet speed samples.
 * Survives SPA route transitions and resets on full page reload.
 */
export function useSpeedHistory({
  enabled,
  rx,
  tx,
  updatedAt,
}: {
  enabled: boolean;
  rx: number;
  tx: number;
  updatedAt: number;
}): readonly SpeedSample[] {
  const samples = useSyncExternalStore(subscribe, getSnapshot, getServerSnapshot);

  useEffect(() => {
    if (!enabled || updatedAt <= 0) return;
    appendSample({ at: updatedAt, rx: Math.max(0, rx), tx: Math.max(0, tx) });
  }, [enabled, rx, tx, updatedAt]);

  return samples;
}
