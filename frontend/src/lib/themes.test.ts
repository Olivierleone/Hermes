import { afterEach, describe, expect, it, vi } from "vitest";

import {
  THEMES,
  DEFAULT_THEME,
  isThemeId,
  resolveTheme,
  loadTheme,
  saveTheme,
  THEME_STORAGE_KEY,
} from "./themes";

/**
 * Verifies supported theme identifiers and safe fallback behavior.
 */
describe("Application themes", () => {
  it("provides seventeen built-in themes", () => {
    expect(THEMES).toHaveLength(17);
  });

  it("uses unique theme identifiers", () => {
    const ids = THEMES.map(theme => theme.id);

    expect(new Set(ids).size).toBe(ids.length);
  });

  it("preserves Hermes as the default theme", () => {
    expect(DEFAULT_THEME).toBe("hermes");
  });

  it("accepts every registered theme", () => {
    for (const theme of THEMES) {
      expect(isThemeId(theme.id)).toBe(true);
    }
  });

  it("supports the Comic Paper theme", () => {
    expect(resolveTheme("comic-paper")).toBe("comic-paper");
  });

  it("rejects unsupported theme identifiers", () => {
    expect(isThemeId("unknown")).toBe(false);
  });

  it("falls back for unknown stored themes", () => {
    expect(resolveTheme("unknown")).toBe(DEFAULT_THEME);
  });

  it("falls back when no preference exists", () => {
    expect(resolveTheme(null)).toBe(DEFAULT_THEME);
  });

  it("rejects invalid preference types", () => {
    for (const value of [undefined, 42, {}, []]) {
      expect(resolveTheme(value)).toBe(DEFAULT_THEME);
    }
  });

  it("provides valid hexadecimal preview colors", () => {
    for (const theme of THEMES) {
      for (const color of [
        theme.background,
        theme.surface,
        theme.accent,
        theme.text,
      ]) {
        expect(color).toMatch(/^#[0-9a-f]{6}$/i);
      }
    }
  });
});


/**
 * Creates isolated browser storage for theme persistence tests.
 *
 * @returns Mock storage implementing the required operations.
 */
function mockThemeStorage() {
  const values = new Map<string, string>();

  const storage = {
    getItem: vi.fn((key: string) => values.get(key) ?? null),
    setItem: vi.fn((key: string, value: string) => {
      values.set(key, value);
    }),
  };

  vi.stubGlobal("localStorage", storage);

  return storage;
}

// Restore browser globals after each persistence test.
afterEach(() => {
  vi.unstubAllGlobals();
});

/**
 * Verifies theme persistence and graceful storage failure handling.
 */
describe("Theme persistence", () => {
  it("restores the default when storage is empty", () => {
    mockThemeStorage();

    expect(loadTheme()).toBe(DEFAULT_THEME);
  });

  it("saves and restores every supported theme", () => {
    const storage = mockThemeStorage();

    for (const theme of THEMES) {
      saveTheme(theme.id);

      expect(storage.setItem).toHaveBeenCalledWith(
        THEME_STORAGE_KEY,
        theme.id
      );

      expect(loadTheme()).toBe(theme.id);
    }
  });

  it("recovers from an invalid stored preference", () => {
    const storage = mockThemeStorage();

    storage.setItem(THEME_STORAGE_KEY, "invalid-theme");

    expect(loadTheme()).toBe(DEFAULT_THEME);
  });

  it("falls back when storage cannot be read", () => {
    vi.stubGlobal("localStorage", {
      getItem: () => {
        throw new Error("Storage unavailable");
      },
    });

    expect(loadTheme()).toBe(DEFAULT_THEME);
  });

  it("handles storage write failures without throwing", () => {
    vi.stubGlobal("localStorage", {
      setItem: () => {
        throw new Error("Storage unavailable");
      },
    });

    expect(() => saveTheme("comic-paper")).not.toThrow();
  });
});


/**
 * Verifies the expanded collection of experimental themes.
 */
describe("Expanded theme collection", () => {
  it.each([
    "cyberpunk",
    "retro-80s",
    "manga-ink",
    "golden-age",
    "terminal",
    "arcade",
    "olympian",
    "vaporwave",
    "gothic",
    "blueprint",
  ])("recognizes the %s theme", theme => {
    expect(isThemeId(theme)).toBe(true);
    expect(resolveTheme(theme)).toBe(theme);
  });
});
