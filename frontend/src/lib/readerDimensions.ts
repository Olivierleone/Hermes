/**
 * Natural image width and height in pixels.
 */
export type PageDimensions = {
  width: number;
  height: number;
};

/**
 * Decodes an image to obtain its intrinsic dimensions.
 * @param url - Image URL.
 * @returns Natural width and height.
 * @throws If image decoding fails.
 */
export async function inspectPage(
  url: string
): Promise<PageDimensions> {
  const image = new Image();
  image.src = url;

  await image.decode();

  return {
    width: image.naturalWidth,
    height: image.naturalHeight,
  };
}

/**
 * Tests whether the image is wider than tall.
 * @param dimensions - Natural image dimensions.
 * @returns True for landscape images.
 */
export function isLandscape(
  dimensions: PageDimensions
): boolean {
  return dimensions.width > dimensions.height;
}

/**
 * Builds an adaptive one- or two-page spread; leaves covers, landscape images and unknown dimensions unpaired.
 * @param start - One-based starting page.
 * @param total - Book length.
 * @param dimensions - Known dimensions by page.
 * @param coverFirst - Whether page one stands alone.
 * @returns Ordered page numbers or an empty array for invalid start.
 */
export function resolveSpread(
  start: number,
  total: number,
  dimensions: Map<number, PageDimensions>,
  coverFirst: boolean
): number[] {
  if (start < 1 || start > total) return [];

  if (coverFirst && start === 1) {
    return [1];
  }

  const first = dimensions.get(start);
  const second = dimensions.get(start + 1);

  if (!first || isLandscape(first)) {
    return [start];
  }

  if (
    start === total ||
    !second ||
    isLandscape(second)
  ) {
    return [start];
  }

  return [start, start + 1];
}
