import { useEffect, useRef, useState } from "react";
import { requestCoverStatus } from "../lib/api";
import { useArtworkRevision } from "./useArtworkRevision";
import { coverUrl } from "../lib/api";
import {
  coverPollDelay,
  MAX_COVER_CHECKS,
} from "../lib/coverPolling";

/**
 * Current display state of a book cover.
 */
export type CoverDisplayState =
  | "image"
  | "pending"
  | "deferred"
  | "failed";

/**
 * Manages lazy cover loading and bounded background polling.
 *
 * Cached artwork loads directly through the browser.
 * Missing artwork is prioritized while its card is visible.
 * Polling stops when the card leaves the viewport or unmounts.
 *
 * @param id - Book identifier.
 * @param modified - Source modification timestamp.
 * @param size - Source archive size.
 * @param enabled - Whether the book supports cover generation.
 * @returns Cover URL, display state, observer reference and image error handler.
 */
export function useCover(
  id: string,
  modified: string,
  size: number,
  enabled: boolean
) {
  const containerRef = useRef<HTMLDivElement>(null);
  const [visible, setVisible] = useState(false);
  const [state, setState] =
    useState<CoverDisplayState>("image");
  const [revision, setRevision] = useState(0);
  const artworkRevision = useArtworkRevision(id);

  const identity = JSON.stringify([
    id, modified, size, enabled, artworkRevision,
  ]);

  const previousIdentity = useRef(identity);

  // Activity can restart effects without changing artwork.
  // Preserve loaded covers and retry URLs across navigation.
  useEffect(() => {
    if (previousIdentity.current === identity) return;

    previousIdentity.current = identity;
    setState("image");
    setRevision(0);
  }, [identity]);

  // Observe nearby cards instead of polling the entire library.
  useEffect(() => {
    const element = containerRef.current;

    if (!element || !enabled) return;

    if (typeof IntersectionObserver === "undefined") {
      setVisible(true);
      return;
    }

    const observer = new IntersectionObserver(
      ([entry]) => {
        setVisible(entry.isIntersecting);

        // Reset deferred polling after leaving the viewport.
        if (!entry.isIntersecting) {
          setState(current =>
            current === "deferred" ? "pending" : current
          );
        }
      },
      { rootMargin: "150px" }
    );

    observer.observe(element);

    return () => observer.disconnect();
  }, [enabled]);

  // Poll only when missing artwork is near the viewport.
  useEffect(() => {
    if (!enabled || !visible || state !== "pending") {
      return;
    }

    const controller = new AbortController();
    let timer: ReturnType<typeof setTimeout> | undefined;
    let attempts = 0;

    /**
     * Requests the current generation state and schedules
     * another bounded check when necessary.
     */
    async function check() {
      if (controller.signal.aborted) return;

      if (attempts >= MAX_COVER_CHECKS) {
        setState("deferred");
        return;
      }

      const attempt = attempts++;

      try {
        const result = await requestCoverStatus(
          id,
          controller.signal
        );

        if (controller.signal.aborted) return;

        if (result.status === "ready") {
          setRevision(value => value + 1);
          setState("image");
          return;
        }

        if (result.status === "failed") {
          setState("failed");
          return;
        }
      } catch {
        if (controller.signal.aborted) return;
      }

      timer = setTimeout(
        check,
        coverPollDelay(attempt)
      );
    }

    void check();

    return () => {
      controller.abort();

      if (timer !== undefined) {
        clearTimeout(timer);
      }
    };
  }, [id, modified, size, enabled, visible, state, artworkRevision]);

  /**
   * Handles an unavailable image by checking its queue state.
   * Stops retrying if an advertised ready image cannot load.
   */
  function onImageError() {
    setState(revision > 0 ? "failed" : "pending");
  }

  const baseUrl = coverUrl(id, modified, size);
  const url = artworkRevision
    ? `${baseUrl}&artwork=${artworkRevision}`
    : baseUrl;

  return {
    containerRef,
    state,
    onImageError,
    url: revision > 0
      ? `${url}&retry=${revision}`
      : url,
  };
}
