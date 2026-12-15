// Inverse-rotated viewport bounds, plus one tile of overscan on every edge.
// Each repeated cycle covers the whole wall even at either animation endpoint.
export function loginMosaicLayout(width: number, height: number) {
  const angle = 22 * Math.PI / 180;
  const coverWidth = width <= 600 ? 100 : Math.max(110, Math.min(180, width * .11));
  const gap = 14;
  const pitchX = coverWidth + gap;
  const pitchY = coverWidth * 22 / 15 + gap;
  const requiredWidth = width * Math.cos(angle) + height * Math.sin(angle);
  const requiredHeight = width * Math.sin(angle) + height * Math.cos(angle);
  const columns = Math.ceil((requiredWidth + 2 * pitchX + gap) / pitchX);
  const rows = Math.ceil((requiredHeight + 2 * pitchY) / pitchY);
  return { coverWidth, columns, rows, width: columns * pitchX - gap, height: rows * pitchY };
}
