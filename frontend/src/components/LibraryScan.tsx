import React from "react";
import type { Library } from "../lib/api";
import type { LibraryScanState } from "../lib/useLibraryScans";

/**
 * Properties for a controlled library scan component.
 */
type Props = {
  library: Library;
  state?: LibraryScanState;
  disabled?: boolean;
  onScan: (libraryId: string) => void;
};

/**
 * Displays scan controls and synchronization results.
 *
 * Scan execution is coordinated by the parent application
 * so navigation does not interrupt scan state.
 *
 * @param props - Library metadata, scan state and callback.
 */
export default function LibraryScan({
  library,
  state,
  disabled = false,
  onScan,
}: Props) {
  const scanning = state?.scanning ?? false;
  const error = state?.error ?? "";
  const result = state?.result ?? null;

  return (
    <div className="library-scan">
      <button
        type="button"
        className="library-scan-button"
        disabled={
          scanning ||
          disabled ||
          !library.rootPath
        }
        onClick={() => onScan(library.id)}
        title={
          library.rootPath
            ? "Scan this library"
            : "Configure the library directory first"
        }
      >
        <span
          aria-hidden="true"
          className={scanning ? "library-scan-spinning" : ""}
        >
          &#8635;
        </span>

        {scanning ? "Scanning..." : "Scan library"}
      </button>

      {scanning && (
        <p className="library-scan-message" role="status">
          Discovering files and synchronizing the library...
        </p>
      )}

      {error && (
        <div className="library-dialog-error" role="alert">
          {error}
        </div>
      )}

      {result && (
        <div className="library-scan-result" role="status">
          <div className="library-scan-heading">
            <strong>Scan completed</strong>

            <span>
              {(result.durationMs / 1000).toFixed(2)}s
            </span>
          </div>

          <div className="library-scan-stats">
            {[
              ["Added", result.added],
              ["Updated", result.updated],
              ["Unchanged", result.unchanged],
              ["Missing", result.missing],
              ["Restored", result.restored],
              ["Total", result.total],
            ].map(([label, value]) => (
              <div key={label} className="library-scan-stat">
                <small>{label}</small>
                <strong>{value.toLocaleString()}</strong>
              </div>
            ))}
          </div>

          <div className="library-scan-timing">
            Discovery: {result.discoveryMs} ms
            {" | "}
            Database: {result.syncMs} ms
          </div>

          {result.missing > 0 && (
            <p className="library-scan-message">
              Missing books were marked unavailable.
              Reading progress has been retained.
            </p>
          )}
        </div>
      )}
    </div>
  );
}
