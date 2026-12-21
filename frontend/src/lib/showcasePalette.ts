export type RGB = {
  r: number;
  g: number;
  b: number;
};

export type ShowcasePalette = {
  primary: string;
  dark: string;
  highlight: string;
  text: string;
};

export const DEFAULT_SHOWCASE_PALETTE: ShowcasePalette = {
  primary: "#30343b",
  dark: "#181a1e",
  highlight: "#555b66",
  text: "#ffffff",
};

function hex(color: RGB): string {
  return "#" + [color.r, color.g, color.b]
    .map(value =>
      Math.round(Math.max(0, Math.min(255, value)))
        .toString(16)
        .padStart(2, "0")
    )
    .join("");
}

function mix(a: RGB, b: RGB, amount: number): RGB {
  return {
    r: a.r + (b.r - a.r) * amount,
    g: a.g + (b.g - a.g) * amount,
    b: a.b + (b.b - a.b) * amount,
  };
}

function luminance(color: RGB): number {
  const linear = (value: number) => {
    const v = value / 255;

    return v <= 0.04045
      ? v / 12.92
      : Math.pow((v + 0.055) / 1.055, 2.4);
  };

  return (
    0.2126 * linear(color.r) +
    0.7152 * linear(color.g) +
    0.0722 * linear(color.b)
  );
}

/**
 * Select a representative colour using bounded RGB buckets.
 * Transparent pixels and near-white backgrounds are excluded.
 */
export function extractShowcasePalette(
  pixels: ArrayLike<number>
): ShowcasePalette {
  const buckets = new Map<
    number,
    { r: number; g: number; b: number; count: number; score: number }
  >();

  const total = Math.floor(pixels.length / 4);
  const stride = Math.max(1, Math.ceil(total / 16384));

  for (let pixel = 0; pixel < total; pixel += stride) {
    const i = pixel * 4;

    const r = pixels[i];
    const g = pixels[i + 1];
    const b = pixels[i + 2];
    const alpha = pixels[i + 3];

    if (alpha < 200) continue;

    const max = Math.max(r, g, b);
    const min = Math.min(r, g, b);
    const saturation = max === 0 ? 0 : (max - min) / max;

    if (min > 235 || max < 12) continue;

    const key =
      (Math.floor(r / 32) << 6) |
      (Math.floor(g / 32) << 3) |
      Math.floor(b / 32);

    const bucket = buckets.get(key) ?? {
      r: 0, g: 0, b: 0, count: 0, score: 0,
    };

    bucket.r += r;
    bucket.g += g;
    bucket.b += b;
    bucket.count++;
    bucket.score += 1 + saturation * 1.5;

    buckets.set(key, bucket);
  }

  let winner: typeof buckets extends Map<number, infer V>
    ? V | undefined
    : never;

  for (const bucket of buckets.values()) {
    if (!winner || bucket.score > winner.score) {
      winner = bucket;
    }
  }

  if (!winner) return DEFAULT_SHOWCASE_PALETTE;

  const primary = {
    r: winner.r / winner.count,
    g: winner.g / winner.count,
    b: winner.b / winner.count,
  };

  const dark = mix(primary, { r: 0, g: 0, b: 0 }, 0.45);
  const highlight = mix(primary, { r: 255, g: 255, b: 255 }, 0.18);

  return {
    primary: hex(primary),
    dark: hex(dark),
    highlight: hex(highlight),
    text: luminance(primary) > 0.179
      ? "#000000"
      : "#ffffff",
  };
}

/**
 * Sample a small canvas rather than processing a full-size cover.
 * No additional network requests or external image services.
 */
export function paletteFromCover(
  image: HTMLImageElement
): ShowcasePalette {
  try {
    if (!image.naturalWidth || !image.naturalHeight) {
      return DEFAULT_SHOWCASE_PALETTE;
    }

    const canvas = document.createElement("canvas");
    canvas.width = 48;
    canvas.height = 72;

    const context = canvas.getContext("2d", {
      willReadFrequently: true,
    });

    if (!context) return DEFAULT_SHOWCASE_PALETTE;

    context.drawImage(image, 0, 0, 48, 72);

    return extractShowcasePalette(
      context.getImageData(0, 0, 48, 72).data
    );
  } catch {
    return DEFAULT_SHOWCASE_PALETTE;
  }
}