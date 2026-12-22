export function relativePagePosition(
  position: number,
  start: number,
  size: number
): number {
  if (
    ![position, start, size].every(Number.isFinite) ||
    size <= 0
  ) return 0.5;

  return Math.max(0, Math.min(1, (position - start) / size));
}

export function restorePagePosition(
  start: number,
  size: number,
  fraction: number,
  viewport: number,
  extent: number
): number {
  if (
    ![start, size, fraction, viewport, extent].every(Number.isFinite) ||
    size <= 0 ||
    viewport <= 0 ||
    extent < 0
  ) return 0;

  const ratio = Math.max(0, Math.min(1, fraction));
  const target = start + size * ratio - viewport / 2;

  return Math.max(
    0,
    Math.min(Math.max(0, extent - viewport), target)
  );
}
