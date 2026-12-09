import type {
  ChronologyIssueLocation,
  ChronologyNode,
} from "./universeApi";

/** A validated local comic preview target. */
export type IssuePreviewTarget = {
  page: number;
  kind: "original_cover" | "issue_start" | "archive_start";
};

/**
 * Rejects location responses that belong to another archive
 * or an outdated version of the current archive.
 */
export function currentIssueLocation(
  node: ChronologyNode,
  location: ChronologyIssueLocation | null,
): ChronologyIssueLocation | null {
  if (
    !node.bookId ||
    !location ||
    location.bookId !== node.bookId ||
    location.sourceModified !== node.coverModified ||
    location.sourceSize !== node.coverSize ||
    location.collectedEdition !== Boolean(node.collectedEdition)
  ) {
    return null;
  }

  return location;
}

/** Validates a one-based page index. */
function validPage(page: number | null): page is number {
  return (
    typeof page === "number" &&
    Number.isSafeInteger(page) &&
    page >= 1 &&
    page <= 20000
  );
}

/**
 * Chooses an original issue cover or an identified issue start.
 *
 * Collection covers are never substituted for original artwork.
 */
export function resolveIssuePreview(
  node: ChronologyNode,
  location: ChronologyIssueLocation | null,
): IssuePreviewTarget | null {
  if (!node.bookId) return null;

  if (!node.collectedEdition) {
    return {
      page: 1,
      kind: "archive_start",
    };
  }

  const current = currentIssueLocation(node, location);

  if (
    !current ||
    current.status !== "located" ||
    !validPage(current.pageStart)
  ) {
    return null;
  }

  if (
    validPage(current.coverPage) &&
    current.coverPage >= current.pageStart
  ) {
    return {
      page: current.coverPage,
      kind: "original_cover",
    };
  }

  return {
    page: current.pageStart,
    kind: "issue_start",
  };
}