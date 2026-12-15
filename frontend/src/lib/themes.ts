import { preferenceStorage } from "./authSession";
/**
 * Supported Hermes application theme identifiers.
 */
export type ThemeId =
  | "hermes"
  | "midnight"
  | "amoled"
  | "light"
  | "crimson"
  | "emerald"
  | "comic-paper"
  | "cyberpunk"
  | "retro-80s"
  | "manga-ink"
  | "golden-age"
  | "terminal"
  | "arcade"
  | "olympian"
  | "vaporwave"
  | "gothic"
  | "blueprint";

/**
 * Theme metadata used by the appearance settings selector.
 */
export type ThemeDefinition = {
  id: ThemeId;
  name: string;
  description: string;
  background: string;
  surface: string;
  accent: string;
  text: string;
};

/**
 * Built-in Hermes themes and their preview palettes.
 */
export const THEMES: readonly ThemeDefinition[] = [
  {
    id: "hermes",
    name: "Hermes",
    description: "Classic black and gold.",
    background: "#0c0c0f",
    surface: "#111115",
    accent: "#f5bd32",
    text: "#fafafa",
  },
  {
    id: "midnight",
    name: "Midnight",
    description: "Deep navy with blue accents.",
    background: "#0b1120",
    surface: "#111b30",
    accent: "#60a5fa",
    text: "#eef2ff",
  },
  {
    id: "amoled",
    name: "AMOLED",
    description: "Pure black with violet accents.",
    background: "#000000",
    surface: "#111111",
    accent: "#a78bfa",
    text: "#ffffff",
  },
  {
    id: "light",
    name: "Light",
    description: "Clean and bright.",
    background: "#f5f5f7",
    surface: "#ffffff",
    accent: "#2563eb",
    text: "#18181b",
  },
  {
    id: "crimson",
    name: "Crimson",
    description: "Dark red and charcoal.",
    background: "#120c0f",
    surface: "#211319",
    accent: "#ef4444",
    text: "#fff1f2",
  },
  {
    id: "emerald",
    name: "Emerald",
    description: "Deep green with jade accents.",
    background: "#0a1210",
    surface: "#101e19",
    accent: "#34d399",
    text: "#ecfdf5",
  },
  {
    id: "comic-paper",
    name: "Comic Paper",
    description: "Vintage printed comics with warm paper and bold ink.",
    background: "#f2e5c4",
    surface: "#e4d3aa",
    accent: "#bb2727",
    text: "#24201a",
  },
  {
    id: "cyberpunk",
    name: "Cyberpunk",
    description: "Electric cyan, neon pink and futuristic neon lighting.",
    background: "#090616",
    surface: "#160c29",
    accent: "#ff00a8",
    text: "#e9ddff",
  },
  {
    id: "retro-80s",
    name: "Retro 80s",
    description: "Synthwave sunsets and retro electronic grids.",
    background: "#20102e",
    surface: "#301640",
    accent: "#ff70a6",
    text: "#fff0f9",
  },
  {
    id: "manga-ink",
    name: "Manga Ink",
    description: "Monochrome manga panels and Japanese screentones.",
    background: "#f5f5f0",
    surface: "#deded8",
    accent: "#161616",
    text: "#111111",
  },
  {
    id: "golden-age",
    name: "Golden Age",
    description: "Vintage 1940s comics with aged paper and classic ink.",
    background: "#eddbad",
    surface: "#cfb780",
    accent: "#bf2828",
    text: "#302519",
  },
  {
    id: "terminal",
    name: "Terminal",
    description: "Green phosphor displays and classic CRT scanlines.",
    background: "#030b05",
    surface: "#07160b",
    accent: "#39ff14",
    text: "#9aff9a",
  },
  {
    id: "arcade",
    name: "Arcade",
    description: "Pixel-inspired styling and vibrant arcade colors.",
    background: "#131126",
    surface: "#221d3e",
    accent: "#ffe135",
    text: "#ffffff",
  },
  {
    id: "olympian",
    name: "Olympian",
    description: "Ivory marble, antique gold and ancient Greek elegance.",
    background: "#f4f0e8",
    surface: "#e2dace",
    accent: "#96712b",
    text: "#322b21",
  },
  {
    id: "vaporwave",
    name: "Vaporwave",
    description: "Dreamlike pink, lavender and turquoise aesthetics.",
    background: "#302245",
    surface: "#4a315d",
    accent: "#ff9de2",
    text: "#fff0ff",
  },
  {
    id: "gothic",
    name: "Gothic",
    description: "Dark stone, crimson accents and dramatic typography.",
    background: "#100d10",
    surface: "#211a20",
    accent: "#b52b45",
    text: "#e7dfe4",
  },
  {
    id: "blueprint",
    name: "Blueprint",
    description: "Architectural grids, technical lettering and white ink.",
    background: "#103a70",
    surface: "#0a2953",
    accent: "#9ddcff",
    text: "#e5f3ff",
  },
];

/**
 * Default application theme.
 */
export const DEFAULT_THEME: ThemeId = "hermes";

/**
 * Versioned storage key for application appearance.
 */
export const THEME_STORAGE_KEY = "hermes.appearance.theme.v1";

/**
 * Determines whether a value identifies a supported theme.
 *
 * @param value - Candidate theme identifier.
 * @returns Whether the identifier is supported.
 */
export function isThemeId(value: unknown): value is ThemeId {
  return THEMES.some(theme => theme.id === value);
}

/**
 * Resolves a stored theme identifier with a safe default.
 *
 * @param value - Previously stored theme identifier.
 * @returns A supported application theme.
 */
export function resolveTheme(value: unknown): ThemeId {
  return isThemeId(value) ? value : DEFAULT_THEME;
}

/**
 * Restores the saved application theme.
 *
 * Falls back to Hermes when browser storage is unavailable.
 *
 * @returns Current application theme.
 */
export function loadTheme(): ThemeId {
  try {
    return resolveTheme(
      preferenceStorage.getItem(THEME_STORAGE_KEY)
    );
  } catch {
    return DEFAULT_THEME;
  }
}

/**
 * Persists the selected application theme.
 *
 * Storage failures do not prevent temporary theme switching.
 *
 * @param theme - Selected application theme.
 */
export function saveTheme(theme: ThemeId): void {
  try {
    preferenceStorage.setItem(THEME_STORAGE_KEY, theme);
  } catch {
    // Appearance remains usable without persistent storage.
  }
}

