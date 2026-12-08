import React, { useState } from "react";
import LibraryDialog from "../components/LibraryDialog";
import AppearanceSettings from "../components/AppearanceSettings";
import CoverGenerationSettings from "../components/CoverGenerationSettings";
import type { ThemeId } from "../lib/themes";
import LibraryScan from "../components/LibraryScan";
import type { LibraryScanState } from "../lib/useLibraryScans";
import type { Library } from "../lib/api";

/**
 * Properties for the application settings page.
 */
type Props = {
  libraries: Library[];
  theme: ThemeId;
  onThemeChange: (theme: ThemeId) => void;
  loading: boolean;
  error: string;
  onRetry: () => void;
  onLibrariesChanged: () => void;
  scanStates: Record<string, LibraryScanState>;
  activeScanId: string | null;
  onScan: (libraryId: string) => void;
};

/**
 * Identifies the active library configuration dialog.
 */
type DialogState =
  | { mode: "create" }
  | { mode: "edit"; library: Library }
  | null;

/**
 * Displays application settings and library administration.
 *
 * Additional settings sections will be introduced as their
 * corresponding functionality becomes available.
 *
 * @param props - Registered libraries and refresh callbacks.
 */
export default function SettingsPage({
  libraries,
  theme,
  onThemeChange,
  loading,
  error,
  onRetry,
  onLibrariesChanged,
  scanStates,
  activeScanId,
  onScan,
}: Props) {
  const [dialog, setDialog] = useState<DialogState>(null);
  const [section, setSection] =
    useState<"libraries" | "appearance" | "covers">("libraries");

  const defaultLibrary = libraries.find(
    library => library.id === "default"
  );

  const canCreate =
    activeScanId === null &&
    !loading &&
    !error &&
    Boolean(defaultLibrary?.rootPath);

  /**
   * Closes the configuration dialog and refreshes library data
   * following a successful create or update request.
   */
  function handleSaved() {
    setDialog(null);
    onLibrariesChanged();
  }

  return (
    <div className="settings-page">
      <div className="library-heading">
        <h1>Settings</h1>
        <p>Manage your Hermes application.</p>
      </div>

      <div className="settings-tabs" aria-label="Settings sections">
        <button
          type="button"
          className={
            section === "libraries" ? "settings-tab-active" : ""
          }
          aria-pressed={section === "libraries"}
          onClick={() => setSection("libraries")}
        >
          Libraries
        </button>

        <button
          type="button"
          className={
            section === "appearance" ? "settings-tab-active" : ""
          }
          aria-pressed={section === "appearance"}
          onClick={() => setSection("appearance")}
        >
          Appearance
        </button>

        <button
          type="button"
          className={
            section === "covers" ? "settings-tab-active" : ""
          }
          aria-pressed={section === "covers"}
          onClick={() => setSection("covers")}
        >
          Cover Generation
        </button>
      </div>

      {section === "libraries" && (
      <section className="settings-section">
        <div className="settings-section-heading">
          <div>
            <h2>Manage libraries</h2>
            <p>
              Configure and organize your collections.
            </p>
          </div>

          <button
            type="button"
            className="library-dialog-primary"
            disabled={!canCreate}
            onClick={() => setDialog({ mode: "create" })}
          >
            + Add library
          </button>
        </div>

        {loading && (
          <div className="settings-message" role="status">
            Loading libraries...
          </div>
        )}

        {error && (
          <div className="settings-message" role="alert">
            <p>{error}</p>

            <button type="button" onClick={onRetry}>
              Retry
            </button>
          </div>
        )}

        {!loading && !error && defaultLibrary &&
          !defaultLibrary.rootPath && (
            <div className="settings-notice">
              Configure your original library directory
              before adding new collections.
            </div>
          )}

        {!loading && !error && libraries.length === 0 && (
          <div className="settings-message">
            No libraries available.
          </div>
        )}

        <div className="settings-library-list">
          {libraries.map(library => (
            <article
              key={library.id}
              className="settings-library-card"
            >
              <div className="settings-library-info">
                <h3>{library.name}</h3>

                <p className="settings-library-path">
                  {library.rootPath || "Directory not configured"}
                </p>

                <div className="settings-library-details">
                  <span>{library.type}</span>
                  <span>
                    {library.bookCount.toLocaleString()} books
                  </span>
                </div>
              </div>

              <div className="settings-library-actions">
                <button
                  type="button"
                  disabled={loading || Boolean(error) || activeScanId !== null}
                  onClick={() => setDialog({
                    mode: "edit",
                    library,
                  })}
                >
                  Configure
                </button>
              </div>
              <LibraryScan
                library={library}
                state={scanStates[library.id]}
                disabled={
                  loading ||
                  Boolean(error) ||
                  activeScanId !== null ||
                  dialog !== null
                }
                onScan={onScan}
              />
            </article>
          ))}
        </div>
      </section>
      )}

      {section === "appearance" && (
        <AppearanceSettings
          theme={theme}
          onThemeChange={onThemeChange}
        />
      )}

      {section === "covers" && (
        <CoverGenerationSettings />
      )}

      {dialog && (
        <LibraryDialog
          library={
            dialog.mode === "edit"
              ? dialog.library
              : undefined
          }
          onClose={() => setDialog(null)}
          onSaved={handleSaved}
        />
      )}
    </div>
  );
}



