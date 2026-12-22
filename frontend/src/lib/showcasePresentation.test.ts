import { describe, expect, it } from "vitest";
import {
  selectPresentationArtwork,
  type ArtworkCandidate,
} from "./showcaseSelection";

function candidate(
  overrides: Partial<ArtworkCandidate> = {},
): ArtworkCandidate {
  return {
    surface: "back",
    sourcePage: 847,
    filename: "page-847.jpg",
    evidence: "ocr_collection",
    reviewRequired: true,
    ...overrides,
  };
}

describe("automatic showcase presentation", () => {
  it("selects the detected Absolute Carnage back", () => {
    const back = candidate();

    expect(
      selectPresentationArtwork([back], "back", 847)
    ).toEqual(back);
  });

  it.each(["comicinfo", "filename", "corroborated"])(
    "accepts unique explicit %s artwork",
    evidence => {
      const back = candidate({ evidence });

      expect(
        selectPresentationArtwork([back], "back", 847)
      ).toEqual(back);
    },
  );

  it("selects explicit spine artwork", () => {
    const spine = candidate({
      surface: "spine",
      sourcePage: 2,
      evidence: "filename",
    });

    expect(
      selectPresentationArtwork([spine], "spine", 847)
    ).toEqual(spine);
  });

  it("rejects multiple back candidates", () => {
    expect(
      selectPresentationArtwork([
        candidate(),
        candidate({ sourcePage: 846 }),
      ], "back", 847)
    ).toBeNull();
  });

  it("rejects conflicting surfaces", () => {
    expect(
      selectPresentationArtwork([
        candidate(),
        candidate({ surface: "front" }),
      ], "back", 847)
    ).toBeNull();
  });

  it.each([
    "ambiguous_filename",
    "ambiguous_comicinfo",
    "multiple_candidates",
    "conflicting_surface",
    "unknown",
  ])("rejects uncertain evidence: %s", evidence => {
    expect(
      selectPresentationArtwork([
        candidate({ evidence }),
      ], "back", 847)
    ).toBeNull();
  });

  it.each([0, -1, 848, 1.5, NaN])(
    "rejects invalid page: %s",
    sourcePage => {
      expect(
        selectPresentationArtwork([
          candidate({ sourcePage, evidence: "filename" }),
        ], "back", 847)
      ).toBeNull();
    },
  );

  it("rejects OCR back evidence on an interior page", () => {
    expect(
      selectPresentationArtwork([
        candidate({ sourcePage: 400 }),
      ], "back", 847)
    ).toBeNull();
  });

  it("rejects OCR evidence for a spine", () => {
    expect(
      selectPresentationArtwork([
        candidate({ surface: "spine" }),
      ], "spine", 847)
    ).toBeNull();
  });

  it("returns null when no artwork exists", () => {
    expect(
      selectPresentationArtwork([], "back", 847)
    ).toBeNull();
  });
});
