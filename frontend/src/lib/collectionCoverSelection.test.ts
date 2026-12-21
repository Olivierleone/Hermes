import { describe, expect, it } from "vitest";
import {
  resolveCollectionCovers,
  type CoverCandidate,
} from "./collectionCoverSelection";

function candidate(
  issueId: string,
  page: number,
  preferred = false,
): CoverCandidate {
  return {
    issueId,
    page,
    state: "ambiguous",
    ambiguous: true,
    reviewRequired: true,
    evidence: [
      {kind: "ocr_issue_number"},
      {kind: "omnibus_contents"},
      {kind: "canonical_identity_metadata"},
      {kind: "collection_duplicate_candidate"},
      ...(preferred
        ? [{kind: "numbered_sequence_preferred"}]
        : []),
    ],
  };
}

describe("automatic collection covers", () => {
  it("selects the preferred cover and retains alternatives", () => {
    const result = resolveCollectionCovers([
      candidate("7",158,true),
      candidate("7",799),
    ],899);

    expect(result.pages["7"]).toBe(158);
    expect(result.conflicts["7"]).toEqual([799]);
  });

  it("resolves multiple independent issue preferences", () => {
    const result = resolveCollectionCovers([
      candidate("1",4,true),
      candidate("1",862),
      candidate("2",50,true),
      candidate("2",862),
      candidate("7",158,true),
      candidate("7",799),
    ],899);

    expect(result.pages["1"]).toBe(4);
    expect(result.pages["2"]).toBe(50);
    expect(result.pages["7"]).toBe(158);
  });

  it("preserves unresolved alternatives", () => {
    const result = resolveCollectionCovers([
      candidate("7",158),
      candidate("7",799),
    ],899);

    expect(result.pages["7"]).toBeUndefined();
    expect(result.conflicts["7"]).toEqual([158,799]);
  });

  it("rejects a preferred page shared by another issue", () => {
    const result = resolveCollectionCovers([
      candidate("7",158,true),
      candidate("7",799),
      candidate("8",158),
    ],899);

    expect(result.pages["7"]).toBeUndefined();
  });

  it("rejects competing preferred locations", () => {
    const result = resolveCollectionCovers([
      candidate("7",158,true),
      candidate("7",799,true),
    ],899);

    expect(result.pages["7"]).toBeUndefined();
  });

  it("rejects invalid archive pages", () => {
    const result = resolveCollectionCovers([
      candidate("7",0,true),
      candidate("7",900,true),
      candidate("7",1.5,true),
    ],899);

    expect(result.pages["7"]).toBeUndefined();
  });

  it("ignores rejected recognition candidates", () => {
    const result = resolveCollectionCovers([
      candidate("7",158,true),
      {...candidate("8",158),state:"rejected"},
    ],899);

    expect(result.pages["7"]).toBe(158);
  });
});
