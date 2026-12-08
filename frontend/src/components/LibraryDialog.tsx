import React, { useEffect, useRef, useState } from "react";

import {
  createLibrary,
  configureLibrary,
  type Library,
  type LibraryType,
  type LibraryInput,
} from "../lib/api";

/**
 * Properties for the library creation and configuration dialog.
 */
type Props = {
  library?: Library;
  onClose: () => void;
  onSaved: (library: Library) => void;
};

/**
 * Supported library categories and their display labels.
 */
const LIBRARY_TYPES: {
  value: LibraryType;
  label: string;
}[] = [
  { value: "comics", label: "Comics" },
  { value: "manga", label: "Manga" },
  { value: "books", label: "Books" },
  { value: "mixed", label: "Mixed collection" },
];

/**
 * Creates a library or updates an existing configuration.
 *
 * Configured root directories cannot be changed without
 * a separate migration operation. Saving never starts a scan.
 *
 * @param props - Existing library and dialog callbacks.
 */
export default function LibraryDialog({
  library,
  onClose,
  onSaved,
}: Props) {
  const dialogRef = useRef<HTMLDialogElement>(null);

  const [name, setName] = useState(library?.name ?? "");
  const [rootPath, setRootPath] = useState(
    library?.rootPath ?? ""
  );
  const [type, setType] = useState<LibraryType>(
    library?.type ?? "comics"
  );

  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");

  const savingRef = useRef(false);

  const rootLocked = Boolean(library?.rootPath);
  const editing = Boolean(library);

  // Native modal dialogs provide focus trapping and
  // prevent interaction with the underlying library page.
  useEffect(() => {
    const dialog = dialogRef.current;

    if (!dialog) return;

    if (!dialog.open) {
      dialog.showModal();
    }

    return () => {
      if (dialog.open) {
        dialog.close();
      }
    };
  }, []);

  /**
   * Closes the dialog unless a save is currently in progress.
   */
  function requestClose() {
    if (!savingRef.current) {
      onClose();
    }
  }

  /**
   * Validates the form and submits its library configuration.
   *
   * @param event - Library form submission event.
   */
  async function handleSubmit(
    event: React.FormEvent<HTMLFormElement>
  ) {
    event.preventDefault();

    if (savingRef.current) return;

    setError("");

    const input: LibraryInput = {
      name: name.trim(),
      rootPath: rootPath.trim(),
      type,
    };

    if (!input.name || !input.rootPath) {
      setError("Library name and server directory are required.");
      return;
    }

    savingRef.current = true;
    setSaving(true);

    let result: Library;

    try {
      result = library
        ? await configureLibrary(library.id, input)
        : await createLibrary(input);
    } catch (e) {
      setError(
        e instanceof Error ? e.message : String(e)
      );

      return;
    } finally {
      savingRef.current = false;
      setSaving(false);
    }

    onSaved(result);
  }

  return (
    <dialog
      ref={dialogRef}
      className="library-dialog"
      aria-labelledby="library-dialog-title"
      onCancel={event => {
        event.preventDefault();
        requestClose();
      }}
    >
      <form onSubmit={handleSubmit}>
        <div className="library-dialog-heading">
          <h2 id="library-dialog-title">
            {editing ? "Configure library" : "Add library"}
          </h2>

          <button
            type="button"
            className="library-dialog-close"
            aria-label="Close dialog"
            disabled={saving}
            onClick={requestClose}
          >
            &times;
          </button>
        </div>

        <div className="library-dialog-fields">
          <label>
            Library name

            <input
              value={name}
              maxLength={100}
              required
              autoFocus
              disabled={saving}
              placeholder="My collection"
              onChange={event => setName(event.target.value)}
            />
          </label>

          <label>
            Library type

            <select
              value={type}
              disabled={saving}
              onChange={event =>
                setType(event.target.value as LibraryType)
              }
            >
              {LIBRARY_TYPES.map(item => (
                <option
                  key={item.value}
                  value={item.value}
                >
                  {item.label}
                </option>
              ))}
            </select>
          </label>

          <label>
            Server directory

            <input
              value={rootPath}
              required
              readOnly={rootLocked}
              disabled={saving}
              placeholder="/path/to/collection"
              onChange={event =>
                setRootPath(event.target.value)
              }
            />

            <small>
              {rootLocked
                ? "Changing a configured directory requires migration."
                : "Enter a directory on the Hermes server, not your client computer."}
            </small>
          </label>
        </div>

        {error && (
          <div
            className="library-dialog-error"
            role="alert"
          >
            {error}
          </div>
        )}

        <div className="library-dialog-footer">
          <button
            type="button"
            disabled={saving}
            onClick={requestClose}
          >
            Cancel
          </button>

          <button
            type="submit"
            className="library-dialog-primary"
            disabled={saving}
          >
            {saving
              ? "Saving..."
              : editing
                ? "Save changes"
                : "Create library"}
          </button>
        </div>
      </form>
    </dialog>
  );
}
