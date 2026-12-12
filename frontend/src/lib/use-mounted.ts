import { useSyncExternalStore } from "react";

const noopSubscribe = () => () => {};

/** True on the client after hydration (and immediately on client navigations). */
export function useMounted(): boolean {
  return useSyncExternalStore(
    noopSubscribe,
    () => true,
    () => false
  );
}
