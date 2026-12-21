import { authFetch, sessionEpoch } from "./authSession";

export const SHOWCASE_TEXTURE_LIMIT = 16 * 1024 * 1024;
export const SHOWCASE_PREVIEW_LIMIT = 64 * 1024 * 1024;

const supportedTypes = new Set([
  "image/jpeg",
  "image/png",
  "image/webp",
  "image/bmp",
  "image/gif",
]);

function checkSession(
  signal: AbortSignal,
  generation: number
): void {
  if (signal.aborted || generation !== sessionEpoch()) {
    throw new DOMException("Cancelled", "AbortError");
  }
}

export async function loadShowcaseImage(
  path: string,
  signal: AbortSignal,
  maxBytes = SHOWCASE_TEXTURE_LIMIT
): Promise<Blob> {
  const generation = sessionEpoch();

  checkSession(signal, generation);

  if (!path.startsWith("/api/books/")) {
    throw new Error("Invalid showcase image path.");
  }

  const response = await authFetch(path, {
    signal,
    cache: "no-store",
  });

  checkSession(signal, generation);

  if (!response.ok) {
    throw new Error(
      `Artwork unavailable (${response.status}).`
    );
  }

  const type = (
    response.headers.get("Content-Type") ?? ""
  ).split(";")[0].trim().toLowerCase();

  if (!supportedTypes.has(type)) {
    throw new Error("Unsupported artwork image.");
  }

  const declaredSize = Number(
    response.headers.get("Content-Length")
  );

  if (declaredSize > maxBytes) {
    await response.body?.cancel();
    throw new Error("Artwork exceeds image size limit.");
  }

  if (!response.body) {
    throw new Error("Artwork image is empty.");
  }

  const reader = response.body.getReader();
  const chunks: ArrayBuffer[] = [];
  let total = 0;

  try {
    while (true) {
      checkSession(signal, generation);

      const { done, value } = await reader.read();

      checkSession(signal, generation);

      if (done) break;

      total += value.byteLength;

      if (total > maxBytes) {
        throw new Error("Artwork exceeds image size limit.");
      }

      const copy = new Uint8Array(value.byteLength);
      copy.set(value);
      chunks.push(copy.buffer);
    }
  } catch (error) {
    try {
      await reader.cancel();
    } catch {
      // The request may already have been cancelled.
    }

    throw error;
  } finally {
    reader.releaseLock();
  }

  checkSession(signal, generation);

  if (total === 0) {
    throw new Error("Artwork image is empty.");
  }

  return new Blob(chunks, { type });
}