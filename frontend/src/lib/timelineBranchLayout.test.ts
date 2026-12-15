import { describe, expect, it } from "vitest";

import {
  calculateBranchOffsets,
  TIMELINE_COLUMN_PITCH,
} from "./timelineBranchLayout";

describe("branch-aware timeline layout", () => {
  it("keeps the selected reality at the origin", () => {
    const result = calculateBranchOffsets(
      "main", ["a", "b"], [],
    );

    expect(result.get("main")).toBe(0);
  });

  it("positions a branch near its documented anchor", () => {
    const result = calculateBranchOffsets(
      "main", ["a", "b", "c"],
      [{
        id: "alternate",
        parentId: "main",
        anchorId: "b",
        nodeIds: ["d"],
      }],
    );

    expect(result.get("alternate"))
      .toBe(TIMELINE_COLUMN_PITCH);
  });

  it("supports nested realities in any input order", () => {
    const result = calculateBranchOffsets(
      "main", ["a", "b"],
      [
        {
          id: "third",
          parentId: "second",
          anchorId: "d",
          nodeIds: ["e"],
        },
        {
          id: "second",
          parentId: "main",
          anchorId: "b",
          nodeIds: ["c", "d"],
        },
      ],
    );

    expect(result.get("third"))
      .toBe(TIMELINE_COLUMN_PITCH * 2);
  });

  it("handles missing anchors without inventing a position", () => {
    const result = calculateBranchOffsets(
      "main", ["a"],
      [{
        id: "alternate",
        parentId: "main",
        anchorId: "unknown",
        nodeIds: [],
      }],
    );

    expect(result.get("alternate")).toBe(0);
  });

  it("terminates safely on cyclic branch data", () => {
    const result = calculateBranchOffsets(
      "main", [],
      [
        {
          id: "a",
          parentId: "b",
          anchorId: "x",
          nodeIds: [],
        },
        {
          id: "b",
          parentId: "a",
          anchorId: "y",
          nodeIds: [],
        },
      ],
    );

    expect(result.get("a")).toBe(0);
    expect(result.get("b")).toBe(0);
  });

  it("does not replace the main reality position", () => {
    const result = calculateBranchOffsets(
      "main", ["a"],
      [{
        id: "main",
        parentId: "main",
        anchorId: "a",
        nodeIds: [],
      }],
    );

    expect(result.get("main")).toBe(0);
  });
});