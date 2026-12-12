import { useCallback, useSyncExternalStore } from "react";

type ClockEntry = {
  now: number;
  listeners: Set<() => void>;
  timer: number | null;
  onVisibility: () => void;
};

const clocks = new Map<number, ClockEntry>();

function getClock(intervalMs: number): ClockEntry {
  let entry = clocks.get(intervalMs);
  if (!entry) {
    entry = {
      now: Date.now(),
      listeners: new Set(),
      timer: null,
      onVisibility: () => {
        if (document.visibilityState === "visible") tickClock(entry!);
      },
    };
    clocks.set(intervalMs, entry);
  }
  return entry;
}

function tickClock(entry: ClockEntry) {
  entry.now = Date.now();
  for (const listener of entry.listeners) listener();
}

function subscribeClock(intervalMs: number, listener: () => void): () => void {
  const entry = getClock(intervalMs);
  if (entry.listeners.size === 0) {
    entry.now = Date.now();
    entry.timer = window.setInterval(() => {
      if (document.visibilityState === "visible") tickClock(entry);
    }, intervalMs);
    document.addEventListener("visibilitychange", entry.onVisibility);
  }
  entry.listeners.add(listener);
  return () => {
    entry.listeners.delete(listener);
    if (entry.listeners.size === 0) {
      if (entry.timer !== null) window.clearInterval(entry.timer);
      entry.timer = null;
      document.removeEventListener("visibilitychange", entry.onVisibility);
      clocks.delete(intervalMs);
    }
  };
}

const getServerNow = () => null;

/**
 * Shared live clock whose server render and hydration are deterministic (null),
 * while client navigations receive the real time on first render with one shared
 * interval per cadence that pauses in background tabs.
 */
export function useHydratedNow(intervalMs = 5_000): number | null {
  const subscribe = useCallback(
    (onChange: () => void) => subscribeClock(intervalMs, onChange),
    [intervalMs]
  );
  const getSnapshot = useCallback(() => getClock(intervalMs).now, [intervalMs]);
  return useSyncExternalStore(subscribe, getSnapshot, getServerNow);
}
