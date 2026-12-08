/**
 * Maximum automatic status checks per cover loading cycle.
 */
export const MAX_COVER_CHECKS = 30;

/**
 * Calculates a bounded polling delay for pending artwork.
 *
 * Uses increasing delays and optional jitter to prevent
 * simultaneous requests from multiple visible book cards.
 *
 * @param attempt - Zero-based polling attempt.
 * @param jitter - Randomization factor between zero and one.
 * @returns Delay in milliseconds.
 */
export function coverPollDelay(
  attempt: number,
  jitter = Math.random()
): number {
  const base = Math.min(
    10000,
    1000 * Math.pow(1.5, Math.max(0, attempt))
  );

  return Math.round(
    base + Math.max(0, Math.min(1, jitter)) * 500
  );
}
