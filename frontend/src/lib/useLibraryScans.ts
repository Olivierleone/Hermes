import { useRef, useState } from "react";

import {
  scanLibrary,
  type LibraryScanResult,
} from "./api";

/**
 * Tracks the current scan state for a registered library.
 */
export type LibraryScanState = {
  scanning: boolean;
  error: string;
  result: LibraryScanResult | null;
};

/**
 * Stores scan states independently for each registered library.
 */
type ScanStates = Record<string, LibraryScanState>;

/**
 * Coordinates library scans across application navigation.
 *
 * Allows only one scan at a time within this application
 * instance and preserves results when Settings is unmounted.
 *
 * @param onCompleted - Refresh callback after synchronization.
 * @returns Scan states and scan management functions.
 */
export function useLibraryScans(onCompleted: () => void) {
  const [states, setStates] = useState<ScanStates>({});
  const [activeLibraryId, setActiveLibraryId] =
    useState<string | null>(null);

  const activeScanRef = useRef<string | null>(null);

  /**
   * Starts a registered library scan and prevents overlapping
   * scan submissions within the current application instance.
   *
   * @param libraryId - Registered library identifier.
   */
  async function startScan(libraryId: string) {
    if (!libraryId || activeScanRef.current !== null) {
      return;
    }

    activeScanRef.current = libraryId;
    setActiveLibraryId(libraryId);

    setStates(previous => ({
      ...previous,
      [libraryId]: {
        scanning: true,
        error: "",
        result: null,
      },
    }));

    try {
      const result = await scanLibrary(libraryId);

      setStates(previous => ({
        ...previous,
        [libraryId]: {
          scanning: false,
          error: "",
          result,
        },
      }));
    } catch (e) {
      setStates(previous => ({
        ...previous,
        [libraryId]: {
          scanning: false,
          error: e instanceof Error ? e.message : String(e),
          result: null,
        },
      }));

      return;
    } finally {
      activeScanRef.current = null;
      setActiveLibraryId(null);
    }

    onCompleted();
  }

  return {
    states,
    activeLibraryId,
    startScan,
  };
}
