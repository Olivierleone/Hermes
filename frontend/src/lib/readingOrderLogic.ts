import type { AutomaticReadingOrder } from "./universeApi";

/** Explains recommendation availability without claiming full coverage. */
export type ReadingOrderState =
  | "conflicting"
  | "blocked"
  | "available"
  | "known-completed"
  | "unavailable";

/**
 * Determines whether the generated plan has a usable next issue.
 *
 * A fully read local collection does not establish that every
 * published issue in the original series is owned.
 */
export function readingOrderState(
  order: AutomaticReadingOrder,
): ReadingOrderState {
  if (order.status === "conflicting") return "conflicting";

  if (order.status !== "suggested") return "unavailable";

  if (order.nextMissing) return "blocked";

  if (order.nextBookId) {
    const entry = order.entries.find(item =>
      item.bookId === order.nextBookId &&
      !item.missing &&
      !item.completed
    );

    return entry ? "available" : "unavailable";
  }

  if (order.entries.length > 0 &&
      order.entries.every(item => item.completed && !item.missing)) {
    return "known-completed";
  }

  return "unavailable";
}

/** Calculates progress against known or explicitly expected positions. */
export function readingOrderProgress(
  order: AutomaticReadingOrder,
) {
  const total = Math.max(
    order.entries.length,
    order.expectedCount ?? 0,
  );

  const completed = Math.min(
    total,
    Math.max(0, order.completedCount),
  );

  return {
    total,
    completed,
    percent: total > 0
      ? Math.round(completed / total * 100)
      : 0,
  };
}

/** Presents source provenance without implying canonical chronology. */
export function readingOrderSource(
  order: AutomaticReadingOrder,
): string {
  if (order.provenance === "series_numbering") {
    return "Local series numbering";
  }

  if (order.provenance === "embedded_metadata") {
    return "Embedded comic metadata";
  }

  return "Local reading-order evidence";
}

/** Prioritizes started plans with an available next known issue. */
export function rankReadingOrders(
  orders: readonly AutomaticReadingOrder[],
): AutomaticReadingOrder[] {
  function priority(order: AutomaticReadingOrder): number {
    const state = readingOrderState(order);

    if (state === "available") {
      return order.completedCount > 0 ? 0 : 1;
    }

    if (state === "blocked") return 2;
    if (state === "known-completed") return 3;
    if (state === "conflicting") return 4;

    return 5;
  }

  return [...orders].sort((a, b) =>
    priority(a) - priority(b) ||
    a.name.localeCompare(b.name) ||
    a.id.localeCompare(b.id)
  );
}