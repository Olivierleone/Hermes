import type { CropRectangle } from "./api";
import { FULL_CROP } from "./artworkCrop";

export type ShowcaseSurface = "front" | "spine" | "back";

export type JacketLayout =
  | "back-spine-front"
  | "front-spine-back";

export type WraparoundSuggestion = {
  front: CropRectangle;
  spine: CropRectangle;
  back: CropRectangle;
};

export function suggestWraparound(
  width: number,
  height: number,
  coverRatio = 2 / 3,
  layout: JacketLayout = "back-spine-front"
): WraparoundSuggestion | null {
  if (
    !Number.isFinite(width) ||
    !Number.isFinite(height) ||
    !Number.isFinite(coverRatio) ||
    width <= 0 ||
    height <= 0 ||
    coverRatio < 0.45 ||
    coverRatio > 1.5
  ) {
    return null;
  }

  const coverWidth = height * coverRatio;
  const spineWidth = width - 2 * coverWidth;
  const spineRatio = spineWidth / height;

  // Reject ordinary covers and implausibly wide jackets.
  // These are geometric suggestions, not detected boundaries.
  if (spineRatio < 0.025 || spineRatio > 0.6) {
    return null;
  }

  const panel = coverWidth / width;
  const middle = spineWidth / width;

  const left: CropRectangle = {
    x: 0,
    y: 0,
    width: panel,
    height: 1,
  };

  const right: CropRectangle = {
    x: 1 - panel,
    y: 0,
    width: panel,
    height: 1,
  };

  const spine: CropRectangle = {
    x: panel,
    y: 0,
    width: middle,
    height: 1,
  };

  return {
    front: layout === "back-spine-front" ? right : left,
    back: layout === "back-spine-front" ? left : right,
    spine,
  };
}

export function suggestSurfaceCrop(
  surface: ShowcaseSurface,
  width: number,
  height: number,
  coverRatio = 2 / 3,
  layout: JacketLayout = "back-spine-front"
): CropRectangle {
  const jacket = suggestWraparound(
    width, height, coverRatio, layout
  );

  return jacket
    ? { ...jacket[surface] }
    : { ...FULL_CROP };
}