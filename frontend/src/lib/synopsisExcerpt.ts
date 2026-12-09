/** Maximum default synopsis excerpt length. */
export const SYNOPSIS_EXCERPT_LIMIT = 600;

/**
 * Produces a bounded excerpt while preserving complete words
 * at the exact truncation boundary.
 */
export function synopsisExcerpt(
  value: string,
  limit = SYNOPSIS_EXCERPT_LIMIT,
): string {
  const text = value.trim();

  if (!Number.isFinite(limit) || limit < 1) {
    return "";
  }

  limit = Math.floor(limit);

  if (text.length <= limit) return text;
  if (limit === 1) return "\u2026";

  const cut = limit - 1;
  const prefix = text.slice(0, cut);

  // Keep the entire prefix when the following character
  // is whitespace or the prefix already ends in whitespace.
  if (
    /\s/.test(text.charAt(cut)) ||
    /\s$/.test(prefix)
  ) {
    return `${prefix.trimEnd()}\u2026`;
  }

  let boundary = -1;

  for (let index = prefix.length - 1; index >= 0; index--) {
    if (/\s/.test(prefix.charAt(index))) {
      boundary = index;
      break;
    }
  }

  const excerpt =
    boundary >= Math.floor(limit * 0.6)
      ? prefix.slice(0, boundary)
      : prefix;

  return `${excerpt.trimEnd()}\u2026`;
}