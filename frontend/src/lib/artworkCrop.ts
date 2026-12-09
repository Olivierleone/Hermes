import type {
  ArtworkMode,
  CropRectangle,
} from "./api";

/** Default selection preserving the entire source image. */
export const FULL_CROP: CropRectangle = {
  x: 0,
  y: 0,
  width: 1,
  height: 1,
};

/** Target aspect ratio matching Hermes library cards. */
export const COVER_ASPECT_RATIO = 2 / 3;

/**
 * Calculates a crop preset using the original image dimensions.
 * Mirrors the backend Smart Crop calculation.
 */
export function suggestCrop(
  width: number,
  height: number,
  mode: ArtworkMode
): CropRectangle {
  if (
    !Number.isFinite(width) ||
    !Number.isFinite(height) ||
    width <= 0 ||
    height <= 0
  ) {
    return { ...FULL_CROP };
  }

  const ratio = width / height;

  if (mode === "original" || mode === "custom") {
    return { ...FULL_CROP };
  }

  if (mode === "smart") {
    if (ratio < 0.85) {
      return { ...FULL_CROP };
    }

    mode = ratio >= 1.15 ? "right" : "center";
  }

  const crop = { ...FULL_CROP };

  if (ratio > COVER_ASPECT_RATIO) {
    crop.width = COVER_ASPECT_RATIO / ratio;

    if (mode === "left") {
      crop.x = 0;
    } else if (mode === "right") {
      crop.x = 1 - crop.width;
    } else {
      crop.x = (1 - crop.width) / 2;
    }
  } else {
    crop.height = ratio / COVER_ASPECT_RATIO;
    crop.y = (1 - crop.height) / 2;
  }

  return crop;
}

/** Constrains a number to a permitted range. */
export function clamp(
  value: number,
  min: number,
  max: number
): number {
  return Math.min(max, Math.max(min, value));
}

/** Keeps a manual crop selection inside its source image. */
export function constrainCrop(
  crop: CropRectangle
): CropRectangle {
  const width = clamp(crop.width, 0.01, 1);
  const height = clamp(crop.height, 0.01, 1);

  return {
    x: clamp(crop.x, 0, 1 - width),
    y: clamp(crop.y, 0, 1 - height),
    width,
    height,
  };
}

/** Moves a selection without changing its dimensions. */
export function moveCrop(
  crop: CropRectangle,
  deltaX: number,
  deltaY: number
): CropRectangle {
  return constrainCrop({
    ...crop,
    x: crop.x + deltaX,
    y: crop.y + deltaY,
  });
}
