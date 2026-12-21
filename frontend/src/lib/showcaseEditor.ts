import type { CropRectangle } from "./api";

export type ShowcaseDraft = {
  source: "archive" | "upload";
  sourcePage: number;
  crop: CropRectangle;
};

function clamp(
  value: number,
  min: number,
  max: number
): number {
  return Number.isFinite(value)
    ? Math.min(max, Math.max(min, value))
    : min;
}

export function minimumCropDimension(
  pixels: number
): number {
  return Number.isFinite(pixels) && pixels >= 1
    ? 1 / pixels
    : 0.01;
}

export function constrainShowcaseCrop(
  crop: CropRectangle,
  imageWidth: number,
  imageHeight: number
): CropRectangle {
  const width = clamp(
    crop.width,
    minimumCropDimension(imageWidth),
    1
  );

  const height = clamp(
    crop.height,
    minimumCropDimension(imageHeight),
    1
  );

  return {
    x: clamp(crop.x, 0, 1 - width),
    y: clamp(crop.y, 0, 1 - height),
    width,
    height,
  };
}

export function moveShowcaseCrop(
  crop: CropRectangle,
  dx: number,
  dy: number,
  imageWidth: number,
  imageHeight: number
): CropRectangle {
  return constrainShowcaseCrop({
    ...crop,
    x: crop.x + dx,
    y: crop.y + dy,
  }, imageWidth, imageHeight);
}

export function isShowcaseDraftDirty(
  draft: ShowcaseDraft,
  baseline: ShowcaseDraft
): boolean {
  if (draft.source !== baseline.source) return true;

  if (
    draft.source === "archive" &&
    draft.sourcePage !== baseline.sourcePage
  ) return true;

  return (
    ["x", "y", "width", "height"] as const
  ).some(field =>
    Math.abs(
      draft.crop[field] - baseline.crop[field]
    ) > 0.000000001
  );
}