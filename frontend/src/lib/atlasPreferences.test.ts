import {
  afterEach,
  beforeEach,
  describe,
  expect,
  it,
} from "vitest";

import {
  defaultAtlasPreferences,
  normalizeAtlasPreferences,
  readAtlasPreferences,
  updateAtlasPreferences,
} from "./atlasPreferences";

import {
  startSession,
  clearSession,
  sessionEpoch,
} from "./authSession";

import {
  writeUniversePreference,
} from "./universePreferences";

const account = {
  id: "atlas-owner",
  username: "atlas-owner",
  role: "admin" as const,
};

beforeEach(() => {
  startSession(account, "fixture-csrf", {});
});

afterEach(() => {
  clearSession();
});

describe("Atlas preference normalization", () => {
  it.each([
    null,
    undefined,
    [],
    "invalid",
    42,
    {},
  ])("restores safe defaults for %j", value => {
    expect(normalizeAtlasPreferences(value))
      .toEqual(defaultAtlasPreferences());
  });

  it("preserves valid navigation state", () => {
    const state = {
      search: "Earth-616",
      page: 3,
      selectedId: 42,
      list: true,
      zoom: 1.75,
      pan: { x: 120, y: -90 },
    };

    expect(normalizeAtlasPreferences(state))
      .toEqual(state);
  });

  it("bounds zoom and pan coordinates", () => {
    expect(normalizeAtlasPreferences({
      zoom: 99,
      pan: { x: -99999, y: 99999 },
    })).toMatchObject({
      zoom: 2.5,
      pan: { x: -3400, y: 2400 },
    });
  });

  it("bounds minimum zoom", () => {
    expect(normalizeAtlasPreferences({
      zoom: -5,
    }).zoom).toBe(0.5);
  });

  it("rejects non-finite viewport coordinates", () => {
    expect(normalizeAtlasPreferences({
      zoom: NaN,
      pan: { x: Infinity, y: -Infinity },
    })).toEqual(defaultAtlasPreferences());
  });

  it.each([
    -1,
    1.5,
    Infinity,
    100001,
    "2",
  ])("rejects invalid page %j", page => {
    expect(normalizeAtlasPreferences({ page }).page)
      .toBe(0);
  });

  it.each([
    0,
    -1,
    1.5,
    Infinity,
    "42",
  ])("rejects invalid selection %j", selectedId => {
    expect(normalizeAtlasPreferences({ selectedId }).selectedId)
      .toBeNull();
  });

  it("trims and bounds search text", () => {
    expect(normalizeAtlasPreferences({
      search: "  Earth-616  ",
    }).search).toBe("Earth-616");

    expect(normalizeAtlasPreferences({
      search: "x".repeat(300),
    }).search).toHaveLength(200);
  });

  it("does not split Unicode code points", () => {
    const character = String.fromCodePoint(0x1F30D);

    const result = normalizeAtlasPreferences({
      search: character.repeat(201),
    });

    expect(Array.from(result.search)).toHaveLength(200);
    expect(result.search).toBe(character.repeat(200));
  });

  it("requires an explicit boolean display mode", () => {
    expect(normalizeAtlasPreferences({
      list: "true",
    }).list).toBe(false);
  });
});

describe("Account-scoped Atlas persistence", () => {
  it("restores saved search and pagination", () => {
    updateAtlasPreferences("marvel", {
      search: "Earth-811",
      page: 4,
    }, sessionEpoch());

    expect(readAtlasPreferences("marvel"))
      .toMatchObject({
        search: "Earth-811",
        page: 4,
      });
  });

  it("merges viewport updates without losing navigation", () => {
    const epoch = sessionEpoch();

    updateAtlasPreferences("marvel", {
      search: "Earth",
      page: 2,
    }, epoch);

    updateAtlasPreferences("marvel", {
      selectedId: 15,
      list: true,
      zoom: 2,
      pan: { x: 100, y: -200 },
    }, epoch);

    expect(readAtlasPreferences("marvel")).toEqual({
      search: "Earth",
      page: 2,
      selectedId: 15,
      list: true,
      zoom: 2,
      pan: { x: 100, y: -200 },
    });
  });

  it("isolates Marvel and DC navigation", () => {
    const epoch = sessionEpoch();

    updateAtlasPreferences("marvel", {
      search: "Earth-616",
      page: 2,
      zoom: 2,
    }, epoch);

    updateAtlasPreferences("dc", {
      search: "Earth-2",
      page: 5,
      list: true,
    }, epoch);

    expect(readAtlasPreferences("marvel"))
      .toMatchObject({
        search: "Earth-616",
        page: 2,
        zoom: 2,
        list: false,
      });

    expect(readAtlasPreferences("dc"))
      .toMatchObject({
        search: "Earth-2",
        page: 5,
        zoom: 1,
        list: true,
      });
  });

  it("isolates separate accounts", () => {
    updateAtlasPreferences("marvel", {
      search: "Private search",
      selectedId: 42,
    }, sessionEpoch());

    startSession({
      ...account,
      id: "other-account",
    }, "other-csrf", {});

    expect(readAtlasPreferences("marvel"))
      .toEqual(defaultAtlasPreferences());
  });

  it("rejects stale session writes", () => {
    const previousEpoch = sessionEpoch();

    startSession({
      ...account,
      id: "other-account",
    }, "other-csrf", {});

    updateAtlasPreferences("marvel", {
      search: "Stale search",
      selectedId: 42,
    }, previousEpoch);

    expect(readAtlasPreferences("marvel"))
      .toEqual(defaultAtlasPreferences());
  });

  it("rejects writes after logout", () => {
    const previousEpoch = sessionEpoch();

    clearSession();

    updateAtlasPreferences("marvel", {
      search: "Stale search",
    }, previousEpoch);

    expect(readAtlasPreferences("marvel"))
      .toEqual(defaultAtlasPreferences());
  });

  it("ignores unsupported franchises", () => {
    updateAtlasPreferences("unknown", {
      search: "Invalid franchise",
    }, sessionEpoch());

    expect(readAtlasPreferences("unknown"))
      .toEqual(defaultAtlasPreferences());
  });

  it("recovers from malformed saved JSON", () => {
    writeUniversePreference(
      "atlas.v1.marvel",
      "{invalid",
    );

    expect(readAtlasPreferences("marvel"))
      .toEqual(defaultAtlasPreferences());
  });

  it("restores preferences supplied by the server", () => {
    const state = {
      ...defaultAtlasPreferences(),
      search: "Earth-1610",
      page: 3,
      selectedId: 16,
      zoom: 1.8,
    };

    startSession(account, "fixture-csrf", {
      "hermes.universe.atlas.v1.marvel":
        JSON.stringify(state),
    });

    expect(readAtlasPreferences("marvel"))
      .toEqual(state);
  });

  it("supports clearing a previous selection", () => {
    const epoch = sessionEpoch();

    updateAtlasPreferences("marvel", {
      selectedId: 42,
    }, epoch);

    updateAtlasPreferences("marvel", {
      selectedId: null,
    }, epoch);

    expect(readAtlasPreferences("marvel").selectedId)
      .toBeNull();
  });
});