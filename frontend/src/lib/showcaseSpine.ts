import type { MetadataResponse } from "./api";

export function getGeneratedSpine(
  bookTitle: string,
  metadata: MetadataResponse | null
) {
  const overrides = metadata?.overrides;
  const extracted = metadata?.extracted;

  const rawTitle =
    (overrides?.title ?? extracted?.title)?.trim() ||
    bookTitle;

  const publisher =
    (overrides?.publisher ?? extracted?.publisher ?? "").trim();

  const writer =
    (overrides?.writer ?? extracted?.writer ?? "").trim();

  const artist =
    (overrides?.penciller ?? extracted?.penciller ?? "").trim();

  const editionSource = `${rawTitle} ${bookTitle}`;

  const edition =
    /\bomnibus\b/i.test(editionSource) ? "OMNIBUS" :
    /\bdeluxe\b/i.test(editionSource) ? "DELUXE EDITION" :
    /\babsolute\b/i.test(editionSource) ? "ABSOLUTE" :
    /\b(epic collection)\b/i.test(editionSource) ? "EPIC COLLECTION" :
    /\b(tpb|trade paperback)\b/i.test(editionSource) ? "COLLECTION" :
    "";

  const volumeMatch = editionSource.match(
    /\b(?:vol(?:ume)?\.?)\s*(\d{1,3})\b/i
  );

  const volume = volumeMatch?.[1] ?? "";

  const title = rawTitle
    .replace(/\b(?:vol(?:ume)?\.?)\s*\d{1,3}\b/gi, "")
    .replace(/\bomnibus\b/gi, "")
    .replace(/\s{2,}/g, " ")
    .replace(/[\s:,-]+$/, "")
    .trim() || rawTitle;

  const creators = [...new Set(
    [writer, artist]
      .filter(Boolean)
      .map(value => value.split(/[,;]/)[0].trim())
      .map(value => value.split(/\s+/).pop() ?? "")
      .filter(Boolean)
  )].join(" / ");

  const brand =
    /^marvel(?: comics| entertainment)?$/i.test(publisher)
      ? "marvel"
      : /^dc(?: comics)?$/i.test(publisher)
        ? "dc"
        : "generic";

  return {
    title,
    publisher: brand === "marvel" ? "MARVEL" :
      brand === "dc" ? "DC" : publisher,
    brand,
    edition,
    volume,
    creators,
  };
}
