import { useEffect, useRef, useState } from "react";

const DEFAULT_DURATION_MS = 280;

function easeOutCubic(t: number): number {
  return 1 - (1 - t) ** 3;
}

function prefersReducedMotion(): boolean {
  return (
    typeof window !== "undefined" && window.matchMedia("(prefers-reduced-motion: reduce)").matches
  );
}

/**
 * Smoothly interpolates numeric updates after initial render with no external dependencies.
 * Initial render and SSR return the target immediately so page load never animates from zero.
 */
export function useAnimatedNumber(target: number, durationMs = DEFAULT_DURATION_MS): number {
  const safeTarget = Number.isFinite(target) ? target : 0;
  const [display, setDisplay] = useState(safeTarget);
  const currentRef = useRef(safeTarget);
  const frameRef = useRef<number | null>(null);

  useEffect(() => {
    if (frameRef.current !== null) {
      window.cancelAnimationFrame(frameRef.current);
      frameRef.current = null;
    }

    const from = currentRef.current;
    if (from === safeTarget || durationMs <= 0 || prefersReducedMotion()) {
      currentRef.current = safeTarget;
      setDisplay(safeTarget);
      return;
    }

    let startAt: number | null = null;
    const step = (now: number) => {
      if (startAt === null) startAt = now;
      const progress = Math.min(1, (now - startAt) / durationMs);
      const next = from + (safeTarget - from) * easeOutCubic(progress);
      currentRef.current = next;
      setDisplay(next);
      if (progress < 1) {
        frameRef.current = window.requestAnimationFrame(step);
      } else {
        currentRef.current = safeTarget;
        frameRef.current = null;
      }
    };

    frameRef.current = window.requestAnimationFrame(step);
    return () => {
      if (frameRef.current !== null) {
        window.cancelAnimationFrame(frameRef.current);
        frameRef.current = null;
      }
    };
  }, [safeTarget, durationMs]);

  return display;
}
