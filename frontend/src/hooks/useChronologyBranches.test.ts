import { describe, expect, it } from "vitest";

import {
  collapseChronologyBranch,
  MAX_EXPANDED_BRANCHES,
  type ExpandedChronologyBranch,
} from "./useChronologyBranches";

/** Constructs a synthetic reality for branch hierarchy tests. */
function reality(
  id: string,
  parent: string,
): ExpandedChronologyBranch {
  return {
    parentContinuityId: parent,
    result: {
      continuity: { id },
      nodes: [],
      connections: [],
      branches: [],
    },
  } as unknown as ExpandedChronologyBranch;
}

/** Returns the remaining reality identities. */
function identities(items: ExpandedChronologyBranch[]) {
  return items.map(item => item.result.continuity.id);
}

describe("multiverse branch integrity", () => {
  it("collapses a single reality", () => {
    const items = [
      reality("alternate", "root"),
      reality("independent", "root"),
    ];

    expect(
      identities(collapseChronologyBranch(items, "alternate")),
    ).toEqual(["independent"]);
  });

  it("recursively collapses all descendants", () => {
    const items = [
      reality("alternate", "root"),
      reality("child", "alternate"),
      reality("grandchild", "child"),
      reality("independent", "root"),
    ];

    expect(
      identities(collapseChronologyBranch(items, "alternate")),
    ).toEqual(["independent"]);
  });

  it("preserves ancestors when collapsing a child", () => {
    const items = [
      reality("alternate", "root"),
      reality("child", "alternate"),
      reality("grandchild", "child"),
    ];

    expect(
      identities(collapseChronologyBranch(items, "child")),
    ).toEqual(["alternate"]);
  });

  it("handles branches stored outside hierarchy order", () => {
    const items = [
      reality("grandchild", "child"),
      reality("child", "alternate"),
      reality("alternate", "root"),
    ];

    expect(
      collapseChronologyBranch(items, "alternate"),
    ).toEqual([]);
  });

  it("preserves unrelated realities", () => {
    const items = [
      reality("first", "root"),
      reality("second", "root"),
      reality("third", "second"),
    ];

    expect(
      identities(collapseChronologyBranch(items, "first")),
    ).toEqual(["second", "third"]);
  });

  it("does not mutate the original branch state", () => {
    const items = [
      reality("alternate", "root"),
      reality("child", "alternate"),
    ];

    collapseChronologyBranch(items, "alternate");

    expect(identities(items)).toEqual(["alternate", "child"]);
  });

  it("handles an empty multiverse", () => {
    expect(
      collapseChronologyBranch([], "unknown"),
    ).toEqual([]);
  });

  it("preserves state for an unknown branch", () => {
    const items = [reality("alternate", "root")];

    expect(
      collapseChronologyBranch(items, "unknown"),
    ).toEqual(items);
  });

  it("keeps simultaneous reality expansion bounded", () => {
    expect(MAX_EXPANDED_BRANCHES).toBe(8);
  });
});