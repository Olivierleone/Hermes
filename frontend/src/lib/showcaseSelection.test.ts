import { describe, expect, it } from "vitest";
import {
  selectAutomaticArtwork,
  type ArtworkCandidate,
} from "./showcaseSelection";

const back: ArtworkCandidate = {
  surface: "back",
  sourcePage: 847,
  filename: "back_cover.jpg",
  evidence: "comicinfo",
  reviewRequired: false,
};

describe("automatic showcase artwork", () => {
  it("selects a unique trusted back cover", () => {
    expect(selectAutomaticArtwork([back], "back", 847))
      .toEqual(back);
  });

  it("rejects uncertain candidates", () => {
    expect(selectAutomaticArtwork(
      [{ ...back, reviewRequired: true }],
      "back", 847,
    )).toBeNull();
  });

  it("rejects conflicting candidates", () => {
    expect(selectAutomaticArtwork(
      [back, { ...back, sourcePage: 846 }],
      "back", 847,
    )).toBeNull();
  });

  it.each([0, -1, 848, 1.5, NaN])(
    "rejects invalid page %s",
    sourcePage => {
      expect(selectAutomaticArtwork(
        [{ ...back, sourcePage }],
        "back", 847,
      )).toBeNull();
    },
  );

  it("does not confuse different surfaces", () => {
    expect(selectAutomaticArtwork([back], "spine", 847))
      .toBeNull();
  });

  it("returns no artwork when candidates are absent", () => {
    expect(selectAutomaticArtwork([], "back", 847))
      .toBeNull();
  });
});
