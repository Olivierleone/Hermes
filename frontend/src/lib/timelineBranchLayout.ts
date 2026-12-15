export type BranchLane = {
  id: string;
  parentId: string;
  anchorId: string;
  nodeIds: string[];
};

export const TIMELINE_CARD_WIDTH = 248;
export const TIMELINE_CARD_GAP = 24;
export const TIMELINE_COLUMN_PITCH =
  TIMELINE_CARD_WIDTH + TIMELINE_CARD_GAP;

/**
 * Calculates approximate branch-lane offsets using documented
 * parent placements, never inferred fictional dates.
 *
 * Each lane retains its own row, avoiding card collisions.
 * Missing anchors and cycles fall back to zero offset.
 */
export function calculateBranchOffsets(
  rootId: string,
  rootNodes: string[],
  branches: BranchLane[],
): Map<string, number> {
  const offsets = new Map<string, number>([[rootId, 0]]);
  const nodes = new Map<string, string[]>([
    [rootId, rootNodes],
  ]);

  const pending = branches.filter(
    branch => branch.id !== rootId,
  );

  for (const branch of pending) {
    nodes.set(branch.id, branch.nodeIds);
  }

  while (pending.length) {
    let progressed = false;

    for (let i = 0; i < pending.length;) {
      const branch = pending[i];

      if (offsets.has(branch.id)) {
        pending.splice(i, 1);
        continue;
      }

      const parentOffset = offsets.get(branch.parentId);

      if (parentOffset === undefined) {
        i++;
        continue;
      }

      const parentNodes =
        nodes.get(branch.parentId) ?? [];

      const index = Math.max(
        0,
        parentNodes.indexOf(branch.anchorId),
      );

      const offset = Math.min(
        12000,
        parentOffset + index * TIMELINE_COLUMN_PITCH,
      );

      offsets.set(branch.id, offset);

      pending.splice(i, 1);
      progressed = true;
    }

    if (!progressed) {
      for (const branch of pending) {
        offsets.set(branch.id, 0);
      }

      break;
    }
  }

  return offsets;
}