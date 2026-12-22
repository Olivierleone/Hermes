export interface ArtworkCandidate {
  surface: string;
  sourcePage: number;
  filename: string;
  evidence: string;
  reviewRequired: boolean;
}

export function selectAutomaticArtwork(
  candidates: readonly ArtworkCandidate[],
  surface: "front" | "spine" | "back",
  pageCount: number,
): ArtworkCandidate | null {
  const matches = candidates.filter(
    candidate => candidate.surface === surface,
  );

  if (matches.length !== 1) return null;

  const candidate = matches[0];

  if (
    !Number.isInteger(candidate.sourcePage) ||
    candidate.sourcePage < 1 ||
    candidate.sourcePage > pageCount ||
    candidate.reviewRequired
  ) {
    return null;
  }

  return candidate;
}

export function selectPresentationArtwork(
  candidates: readonly ArtworkCandidate[],
  surface: "front" | "spine" | "back",
  pageCount: number,
): ArtworkCandidate | null {
  const matches = candidates.filter(c => c.surface === surface);
  if (matches.length !== 1) return null;

  const c = matches[0];

  if (
    !Number.isInteger(c.sourcePage) ||
    c.sourcePage < 1 ||
    c.sourcePage > pageCount
  ) return null;

  if (candidates.some(other =>
    other !== c &&
    other.sourcePage === c.sourcePage &&
    other.surface !== c.surface
  )) return null;

  const explicit = [
    "comicinfo", "filename", "corroborated"
  ].includes(c.evidence);

  const visualBack =
    surface === "back" &&
    c.sourcePage === pageCount &&
    c.evidence === "ocr_collection";

  return explicit || visualBack ? c : null;
}
