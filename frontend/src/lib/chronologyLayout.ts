import type { ChronologyNode } from "./universeApi";

/** Groups placements sharing the same documented fictional start year. */
export type ChronologyColumn = {
  year: number;
  nodes: ChronologyNode[];
};

/** Separates dated placements from stories without numeric fictional dates. */
export type ChronologyLayout = {
  columns: ChronologyColumn[];
  undated: ChronologyNode[];
};

/** Formats fictional calendar years independently of publication dates. */
export function formatFictionalYear(
  year: number,
  calendar: string,
): string {
  if (calendar === "bby_aby") {
    if (year < 0) return `${Math.abs(year)} BBY`;
    if (year > 0) return `${year} ABY`;

    return "0 BBY / ABY";
  }

  if (calendar === "gregorian") {
    if (year < 0) return `${Math.abs(year)} BCE`;
    if (year === 0) return "Year 0";
    return `${year} CE`;
  }

  return `Year ${year}`;
}

/** Formats a sourced placement date without inventing missing information. */
export function formatPlacementDate(
  node: ChronologyNode,
  calendar: string,
): string {
  if (node.dateLabel.trim()) {
    return node.dateLabel;
  }

  const start = node.fictionalStartYear;
  const end = node.fictionalEndYear;

  if (start === null) {
    if (node.precision === "era") {
      return "Documented era";
    }

    if (node.precision === "relative") {
      return "Relative chronology";
    }

    return "Fictional date unknown";
  }

  const first = formatFictionalYear(start, calendar);

  if (end !== null && end !== start) {
    return `${first} - ${formatFictionalYear(end, calendar)}`;
  }

  if (node.precision === "approximate") {
    return `Approx. ${first}`;
  }

  return first;
}

/**
 * Builds ordered fictional-year columns.
 *
 * Columns use equal visual spacing rather than proportional
 * time intervals, allowing distant eras to remain readable.
 * No story relationships or fictional dates are inferred.
 */
export function buildChronologyLayout(
  nodes: readonly ChronologyNode[],
): ChronologyLayout {
  const groups = new Map<number, ChronologyNode[]>();
  const undated: ChronologyNode[] = [];

  for (const node of nodes) {
    const year = node.fictionalStartYear;

    if (year === null || !Number.isSafeInteger(year)) {
      undated.push(node);
      continue;
    }

    const group = groups.get(year);

    if (group) {
      group.push(node);
    } else {
      groups.set(year, [node]);
    }
  }

  const columns = Array.from(groups, ([year, entries]) => ({
    year,
    nodes: entries,
  })).sort((a, b) => a.year - b.year);

  return { columns, undated };
}