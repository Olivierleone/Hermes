import {
  readUniversePreference,
  writeUniversePreference,
} from "../lib/universePreferences";

import { useEffect, useRef, useState } from "react";

import {
  getAnchoredChronology,
  type ChronologyBranch,
  type ChronologyResult,
} from "../lib/universeApi";

/** Maximum simultaneously expanded alternate realities. */
export const MAX_EXPANDED_BRANCHES = 8;

/** A loaded reality and the documented relationship that opened it. */
export type ExpandedChronologyBranch = {
  parentContinuityId: string;
  branch: ChronologyBranch;
  result: ChronologyResult;
};

/** Removes a reality and all branches expanded from its descendants. */
export function collapseChronologyBranch(
  expanded: ExpandedChronologyBranch[],
  continuityId: string,
): ExpandedChronologyBranch[] {
  const removed = new Set([continuityId]);

  let changed = true;

  while (changed) {
    changed = false;

    for (const item of expanded) {
      if (
        removed.has(item.parentContinuityId) &&
        !removed.has(item.result.continuity.id)
      ) {
        removed.add(item.result.continuity.id);
        changed = true;
      }
    }
  }

  return expanded.filter(
    item => !removed.has(item.result.continuity.id),
  );
}

/**
 * Loads connected realities only when requested.
 *
 * A reality appears at most once, requests are cancellable,
 * and collapsing a parent removes its descendant pages.
 */
export function useChronologyBranches(
  root: ChronologyResult | null,
  pageIdentity?: string,
) {
  const [expanded, setExpanded] =
    useState<ExpandedChronologyBranch[]>([]);

  const [loadingId, setLoadingId] = useState("");
  const [error, setError] = useState("");

  const request = useRef<AbortController | null>(null);
  const identity = pageIdentity ?? root;
  const restoredIdentity = useRef<typeof identity | undefined>(
    undefined,
  );

  const [restoredFor, setRestoredFor] =
    useState<typeof identity | undefined>(undefined);

  const ready = Boolean(root);

  /** Stores only identifiers of explicitly expanded realities. */
  function saveBranches(items: ExpandedChronologyBranch[]) {
    if (!pageIdentity) return;

    writeUniversePreference(
      `branches.${pageIdentity}`,
      JSON.stringify(items.map(item => ({
        parentId: item.parentContinuityId,
        connectionId: item.branch.connection.id,
      }))),
    );
  }

  /**
   * Restores saved branches in parent-first order.
   * All destinations must still exist in current documented data.
   */
  useEffect(() => {
    request.current?.abort();
    request.current = null;
    setLoadingId("");

    if (!root || !ready) return;

    if (restoredIdentity.current === identity) {
      return () => {
        request.current?.abort();
        request.current = null;
      };
    }

    setExpanded([]);
    setError("");

    const controller = new AbortController();
    request.current = controller;

    /** Rebuilds the saved graph using bounded, cancellable requests. */
    async function restore() {
      const restored: ExpandedChronologyBranch[] = [];

      try {
        const raw: unknown = JSON.parse(
          pageIdentity
            ? readUniversePreference(
                `branches.${pageIdentity}`, "[]",
              )
            : "[]",
        );

        const saved = Array.isArray(raw)
          ? raw.slice(0, MAX_EXPANDED_BRANCHES)
          : [];

        const loaded = new Map<string, ChronologyResult>();

        loaded.set(root!.continuity.id, root!);

        for (const entry of saved) {
          if (controller.signal.aborted) return;

          if (
            !entry ||
            typeof entry.parentId !== "string" ||
            typeof entry.connectionId !== "string"
          ) continue;

          const parent = loaded.get(entry.parentId);

          const branch = parent?.branches?.find(
            item => item.connection.id === entry.connectionId,
          );

          if (
            !branch ||
            loaded.has(branch.targetContinuityId)
          ) continue;

          setLoadingId(branch.connection.id);

          const result = await getAnchoredChronology(
            branch.targetContinuityId,
            branch.targetPlacementId,
            controller.signal,
          );

          if (controller.signal.aborted) return;

          if (
            result.continuity.id !== branch.targetContinuityId ||
            !result.nodes.some(
              node => node.id === branch.targetPlacementId,
            )
          ) continue;

          loaded.set(result.continuity.id, result);

          restored.push({
            parentContinuityId: entry.parentId,
            branch,
            result,
          });
        }
      } catch {
        if (!controller.signal.aborted) {
          setError("Some saved realities could not be restored.");
        }
      } finally {
        if (!controller.signal.aborted) {
          restoredIdentity.current = identity;
          setExpanded(restored);
          setRestoredFor(identity);
          setLoadingId("");
          request.current = null;
        }
      }
    }

    void restore();

    return () => {
      controller.abort();
      request.current?.abort();
      request.current = null;
    };
  }, [identity, ready]);

  const restoring = ready && restoredFor !== identity;

  /** Loads or collapses a documented alternate reality. */
  async function toggle(
    parentContinuityId: string,
    branch: ChronologyBranch,
  ) {
    if (!root || restoring || request.current) return;

    const target = branch.targetContinuityId;

    setError("");

    if (target === root.continuity.id) return;

    const existing = expanded.find(
      item => item.result.continuity.id === target,
    );

    if (existing) {
      if (
        existing.branch.connection.id ===
        branch.connection.id
      ) {
        const next = collapseChronologyBranch(expanded, target);
        saveBranches(next);
        setExpanded(next);
      }

      return;
    }

    if (expanded.length >= MAX_EXPANDED_BRANCHES) {
      setError("Collapse a branch before expanding another reality.");
      return;
    }

    const controller = new AbortController();

    request.current = controller;
    setLoadingId(branch.connection.id);

    try {
      const result = await getAnchoredChronology(
        target,
        branch.targetPlacementId,
        controller.signal,
      );

      if (controller.signal.aborted) return;

      if (
        result.continuity.id !== target ||
        !result.nodes.some(
          node => node.id === branch.targetPlacementId,
        )
      ) {
        throw new Error("The documented destination is unavailable.");
      }

      const next = [
        ...expanded,
        { parentContinuityId, branch, result },
      ];

      saveBranches(next);
      setExpanded(next);
    } catch (error) {
      if (!controller.signal.aborted) {
        setError(
          error instanceof Error ? error.message : String(error),
        );
      }
    } finally {
      if (request.current === controller) {
        request.current = null;
        setLoadingId("");
      }
    }
  }

  return {
    expanded: restoring ? [] : expanded,
    loadingId,
    error,
    toggle,
    restoring,
  };
}