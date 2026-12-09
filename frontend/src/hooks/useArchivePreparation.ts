import { useEffect, useRef } from "react";
import { prepareArchive } from "../lib/api";

const MINIMUM_SIZE = 256 * 1024 * 1024;
const HOVER_DELAY = 400;

// Bound speculative network activity across all mounted book cards.
let preparationInFlight = false;

export function useArchivePreparation(
  id: string,
  format: string,
  size: number
) {
  const timer = useRef<number | null>(null);

  function cancel() {
    if (timer.current !== null) {
      window.clearTimeout(timer.current);
      timer.current = null;
    }
  }

  function schedule() {
    cancel();

    if (
      format.toLowerCase() !== "cbr" ||
      size < MINIMUM_SIZE ||
      preparationInFlight
    ) {
      return;
    }

    timer.current = window.setTimeout(() => {
      timer.current = null;

      if (preparationInFlight) {
        return;
      }

      preparationInFlight = true;

      void prepareArchive(id)
        .catch(() => {
          // Speculative preparation must never interrupt reading.
        })
        .finally(() => {
          preparationInFlight = false;
        });
    }, HOVER_DELAY);
  }

  useEffect(() => {
    return cancel;
  }, [id, format, size]);

  return { schedule, cancel };
}