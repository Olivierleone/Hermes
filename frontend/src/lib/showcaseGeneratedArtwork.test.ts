import { describe, expect, it } from "vitest";
import type { MetadataResponse } from "./api";
import { getGeneratedSpine } from "./showcaseSpine";
import { getGeneratedBack } from "./showcaseBack";

type Fields = {
  title?: string | null;
  publisher?: string | null;
  writer?: string | null;
  penciller?: string | null;
  summary?: string | null;
};

function metadata(
  extracted: Fields = {},
  overrides: Fields = {}
): MetadataResponse {
  return {
    bookId: "test-book",
    title: "Test collection",
    extracted: {
      bookId: "test-book",
      ...extracted,
    },
    overrides: {
      bookId: "test-book",
      ...overrides,
    },
  } as MetadataResponse;
}

describe("generated showcase spine", () => {
  it("falls back to the library title without metadata", () => {
    const result = getGeneratedSpine("Test Comic", null);

    expect(result.title).toBe("Test Comic");
    expect(result.publisher).toBe("");
    expect(result.brand).toBe("generic");
    expect(result.creators).toBe("");
  });

  it("recognizes Marvel Comics", () => {
    const result = getGeneratedSpine(
      "Test Comic",
      metadata({ publisher: "Marvel Comics" })
    );

    expect(result.brand).toBe("marvel");
    expect(result.publisher).toBe("MARVEL");
  });

  it("recognizes DC Comics", () => {
    const result = getGeneratedSpine(
      "Test Comic",
      metadata({ publisher: "DC Comics" })
    );

    expect(result.brand).toBe("dc");
    expect(result.publisher).toBe("DC");
  });

  it("preserves an independent publisher", () => {
    const result = getGeneratedSpine(
      "Test Comic",
      metadata({ publisher: "Image Comics" })
    );

    expect(result.brand).toBe("generic");
    expect(result.publisher).toBe("Image Comics");
  });

  it("extracts an omnibus edition", () => {
    const result = getGeneratedSpine(
      "Absolute Carnage Omnibus",
      null
    );

    expect(result.edition).toBe("OMNIBUS");
    expect(result.title).toBe("Absolute Carnage");
  });

  it("extracts the volume number", () => {
    const result = getGeneratedSpine(
      "Thor Omnibus Vol. 2",
      null
    );

    expect(result.volume).toBe("2");
    expect(result.title).toBe("Thor");
  });

  it("recognizes a deluxe edition", () => {
    expect(
      getGeneratedSpine("Batman Deluxe Edition", null).edition
    ).toBe("DELUXE EDITION");
  });

  it("prefers manual title and publisher overrides", () => {
    const result = getGeneratedSpine(
      "Original",
      metadata(
        { title: "Extracted", publisher: "Marvel" },
        { title: "Corrected", publisher: "DC Comics" }
      )
    );

    expect(result.title).toBe("Corrected");
    expect(result.brand).toBe("dc");
  });

  it("inherits extracted values from null overrides", () => {
    const result = getGeneratedSpine(
      "Original",
      metadata(
        { title: "Extracted", publisher: "Marvel" },
        { title: null, publisher: null }
      )
    );

    expect(result.title).toBe("Extracted");
    expect(result.brand).toBe("marvel");
  });

  it("deduplicates creator surnames", () => {
    const result = getGeneratedSpine(
      "Test Comic",
      metadata({
        writer: "Jack Kirby",
        penciller: "Jack Kirby",
      })
    );

    expect(result.creators).toBe("Kirby");
  });
});

describe("generated showcase back", () => {
  it("does not invent missing metadata", () => {
    expect(getGeneratedBack(null)).toEqual({
      summary: "",
      creators: "",
    });
  });

  it("normalizes synopsis whitespace", () => {
    const result = getGeneratedBack(
      metadata({ summary: "  First line.\n\n Second line.  " })
    );

    expect(result.summary).toBe("First line. Second line.");
  });

  it("preserves full creator names", () => {
    const result = getGeneratedBack(
      metadata({
        writer: "Leah Williams",
        penciller: "Federico Vincentini",
      })
    );

    expect(result.creators).toBe(
      "Leah Williams / Federico Vincentini"
    );
  });

  it("deduplicates identical creators", () => {
    const result = getGeneratedBack(
      metadata({
        writer: " Jack Kirby ",
        penciller: "Jack Kirby",
      })
    );

    expect(result.creators).toBe("Jack Kirby");
  });

  it("prefers manual synopsis and creator overrides", () => {
    const result = getGeneratedBack(
      metadata(
        { summary: "Original", writer: "Original writer" },
        { summary: "Corrected", writer: "Corrected writer" }
      )
    );

    expect(result.summary).toBe("Corrected");
    expect(result.creators).toBe("Corrected writer");
  });

  it("inherits metadata from null overrides", () => {
    const result = getGeneratedBack(
      metadata(
        { summary: "Original", writer: "Original writer" },
        { summary: null, writer: null }
      )
    );

    expect(result.summary).toBe("Original");
    expect(result.creators).toBe("Original writer");
  });

  it("respects intentionally empty overrides", () => {
    const result = getGeneratedBack(
      metadata(
        { summary: "Original", writer: "Original writer" },
        { summary: "", writer: "" }
      )
    );

    expect(result.summary).toBe("");
    expect(result.creators).toBe("");
  });

  it("omits missing creator fields", () => {
    const result = getGeneratedBack(
      metadata({ penciller: "Jack Kirby" })
    );

    expect(result.summary).toBe("");
    expect(result.creators).toBe("Jack Kirby");
  });
});
