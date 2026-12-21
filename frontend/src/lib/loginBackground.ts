import { authFetch, sessionEpoch } from "./authSession";

const key = "hermes.login.background.v1";
const enabledKey = "hermes.login.background.enabled.v1";
const refreshKey = "hermes.login.background.refresh.v1";

const MAX_COVERS = 48;
const MAX_IMAGE_LENGTH = 41000;
const STORAGE_BUDGET = 2_000_000;
const PAGE_SIZE = 48;
const MAX_SAMPLE_PAGES = 8;

let generation = 0;

type CoverBook = { id: string };

function shuffle<T>(values: T[]): T[] {
  const result = [...values];
  for (let i = result.length - 1; i > 0; i--) {
    const j = Math.floor(Math.random() * (i + 1));
    [result[i], result[j]] = [result[j], result[i]];
  }
  return result;
}

export function backgroundEnabled(): boolean {
  try {
    return localStorage.getItem(enabledKey) !== "off";
  } catch {
    return false;
  }
}

export function enableBackground() {
  localStorage.setItem(enabledKey, "on");
}

export function requestBackgroundRefresh() {
  try {
    localStorage.removeItem(refreshKey);
  } catch {}
}

export function backgroundNeedsRefresh(): boolean {
  if (!backgroundEnabled()) return false;
  try {
    if (!rememberedCovers().length) return true;
    const last = Number(localStorage.getItem(refreshKey) || 0);
    return Date.now() - last > 12 * 60 * 60 * 1000;
  } catch {
    return false;
  }
}

export function rememberedCovers(): string[] {
  if (!backgroundEnabled()) return [];
  try {
    const value: unknown = JSON.parse(
      localStorage.getItem(key) || "[]"
    );
    if (!Array.isArray(value)) return [];

    return [...new Set(value.filter(
      (v): v is string =>
        typeof v === "string" &&
        v.startsWith("data:image/jpeg;base64,") &&
        v.length < 65000
    ))].slice(0, MAX_COVERS);
  } catch {
    return [];
  }
}

export function forgetBackground() {
  generation++;
  try {
    localStorage.setItem(enabledKey, "off");
  } catch {}
  try {
    localStorage.removeItem(key);
    localStorage.removeItem(refreshKey);
  } catch {}
}

async function getBookPage(offset: number, signal?: AbortSignal) {
  const response = await authFetch(
    `/api/books?limit=${PAGE_SIZE}&offset=${offset}`,
    { signal }
  );

  if (!response.ok) {
    throw new Error("Unable to sample library covers");
  }

  const result = await response.json();
  const items = result.books ?? result.items ??
    result.results ?? result.data;

  if (!Array.isArray(items) ||
      !Number.isSafeInteger(result.total) ||
      result.total < 0) {
    throw new Error("Unexpected library response");
  }

  const books: CoverBook[] = items.filter(
    (book: CoverBook) =>
      book && typeof book.id === "string"
  );

  return { books, total: result.total as number };
}

export async function rememberBackground(signal?: AbortSignal) {
  if (!backgroundEnabled()) {
    throw new Error("Remembered backgrounds are disabled");
  }

  const session = sessionEpoch();
  const operation = ++generation;

  const check = () => {
    if (signal?.aborted ||
        session !== sessionEpoch() ||
        operation !== generation ||
        !backgroundEnabled()) {
      throw new Error("Background cancelled");
    }
  };

  check();
  const first = await getBookPage(0, signal);
  check();

  const pageCount = Math.ceil(first.total / PAGE_SIZE);
  if (!pageCount) {
    throw new Error("No library covers available");
  }

  const pages = new Set<number>();

  while (pages.size < Math.min(pageCount, MAX_SAMPLE_PAGES)) {
    pages.add(Math.floor(Math.random() * pageCount));
  }

  const candidates = new Map<string, CoverBook>();

  for (const page of pages) {
    check();

    const result = page === 0
      ? first
      : await getBookPage(page * PAGE_SIZE, signal);

    check();

    for (const book of result.books) {
      candidates.set(book.id, book);
    }
  }

  const books = shuffle([...candidates.values()]);
  const images: string[] = [];
  let storedLength = 2;

  for (const book of books.slice(0, 96)) {
    check();

    if (images.length >= MAX_COVERS) break;

    try {
      const cover = await authFetch(
        `/api/books/${encodeURIComponent(book.id)}/cover`,
        { signal }
      );

      check();

      if (!cover.ok) continue;

      const blob = await cover.blob();
      check();
      if (blob.size > 2_000_000) continue;

      const bitmap = await createImageBitmap(blob);

      try {
        check();
        const canvas = document.createElement("canvas");
        canvas.width = 300;
        canvas.height = 440;

        const context = canvas.getContext("2d");

        if (context) {
          context.drawImage(bitmap, 0, 0, 300, 440);

          for (const quality of [.8, .65, .5, .4]) {
            const data = canvas.toDataURL("image/jpeg", quality);

            if (data.length <= MAX_IMAGE_LENGTH &&
                storedLength + data.length + 3 <= STORAGE_BUDGET) {
              if (!images.includes(data)) {
                images.push(data);
                storedLength += data.length + 3;
              }
              break;
            }
          }
        }
      } finally {
        bitmap.close();
      }
    } catch {
      check();
    }

    await new Promise(resolve => setTimeout(resolve, 30));
  }

  check();

  if (!images.length) {
    throw new Error("No cached covers are available yet");
  }

  // Gracefully handle smaller browser storage quotas.
  const selected = shuffle(images);

  while (selected.length) {
    check();

    try {
      localStorage.setItem(key, JSON.stringify(selected));
      break;
    } catch {
      if (selected.length <= 1) {
        throw new Error("Browser storage is unavailable");
      }
      selected.splice(Math.max(1, selected.length - 4));
    }
  }

  try {
    localStorage.setItem(refreshKey, String(Date.now()));
  } catch {}
}
