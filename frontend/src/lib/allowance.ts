export const GIB = 1024 ** 3;

const DECIMAL_PATTERN = /^(?:\d+(?:\.\d+)?|\.\d+)$/;
const PARTIAL_DECIMAL_PATTERN = /^\d*\.?\d*$/;

const gibFormatter = new Intl.NumberFormat("en-US", {
  maximumFractionDigits: 6,
  useGrouping: false,
});

export function parseAllowanceBytes(raw: string): number | null {
  const trimmed = raw.trim();
  if (!DECIMAL_PATTERN.test(trimmed)) return null;
  const gib = Number(trimmed);
  if (!Number.isFinite(gib) || gib <= 0) return null;
  const bytes = gib * GIB;
  if (!Number.isSafeInteger(bytes)) return null;
  return bytes;
}

export function isPartialPositiveDecimal(raw: string): boolean {
  const trimmed = raw.trim();
  if (trimmed === "") return true;
  if (!PARTIAL_DECIMAL_PATTERN.test(trimmed)) return false;
  const parsed = Number(trimmed);
  return !Number.isFinite(parsed) || parsed * GIB <= Number.MAX_SAFE_INTEGER;
}

export function formatAllowanceGib(bytes: number): string {
  return gibFormatter.format(bytes / GIB);
}
