import type { MetadataResponse } from "./api";

export function getGeneratedBack(
  metadata: MetadataResponse | null
) {
  const overrides = metadata?.overrides;
  const extracted = metadata?.extracted;

  const summary = (
    overrides?.summary ??
    extracted?.summary ??
    ""
  ).replace(/\s+/g, " ").trim();

  const creators = [...new Set([
    overrides?.writer ?? extracted?.writer ?? "",
    overrides?.penciller ?? extracted?.penciller ?? "",
  ].map(value => value.trim()).filter(Boolean))].join(" / ");

  return { summary, creators };
}
