import { useEffect, useRef, useState } from "react";
import { invalidateArtwork } from "../hooks/useArtworkRevision";
import type { PointerEvent } from "react";

import {
  artworkPreviewUrl,
  getBookArtwork,
  saveBookArtwork,
  resetBookArtwork,
  uploadBookArtwork,
} from "../lib/api";

import type {
  Book,
  ArtworkMode,
  CropRectangle,
} from "../lib/api";

import {
  FULL_CROP,
  suggestCrop,
  constrainCrop,
  moveCrop,
} from "../lib/artworkCrop";

/** Properties for the reusable manual artwork editor. */
type ArtworkEditorProps = {
  book: Book;
  onSaved: () => void;
};

/** Tracks the original position of a dragged crop selection. */
type DragState = {
  x: number;
  y: number;
  crop: CropRectangle;
};

/** Available artwork selection presets. */
const PRESETS: {
  value: ArtworkMode;
  label: string;
}[] = [
  { value: "original", label: "Original" },
  { value: "smart", label: "Smart Crop" },
  { value: "left", label: "Left" },
  { value: "right", label: "Right" },
  { value: "center", label: "Center" },
];

/** Interactive original-resolution artwork crop editor. */
export function ArtworkEditor({
  book,
  onSaved,
}: ArtworkEditorProps) {
  const [page, setPage] = useState(1);
  const [source, setSource] =
    useState<"archive" | "upload">("archive");
  const [hasUpload, setHasUpload] = useState(false);
  const [previewRevision, setPreviewRevision] = useState("");
  const uploadRef = useRef<HTMLInputElement>(null);
  const [mode, setMode] =
    useState<ArtworkMode>("original");

  const [crop, setCrop] =
    useState<CropRectangle>({ ...FULL_CROP });

  const [dimensions, setDimensions] = useState({
    width: 0,
    height: 0,
  });

  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");
  const [message, setMessage] = useState("");
  const [justSaved, setJustSaved] = useState(false);

  // Clear the temporary save confirmation automatically.
  useEffect(() => {
    if (!justSaved) return;

    const timer = window.setTimeout(() => {
      setJustSaved(false);
    }, 2000);

    return () => window.clearTimeout(timer);
  }, [justSaved]);

  const imageRef = useRef<HTMLImageElement>(null);
  const dragRef = useRef<DragState | null>(null);

  const sourceUrl = artworkPreviewUrl(
    book.id,
    page,
    source,
    previewRevision
  );

  const ready =
    dimensions.width > 0 &&
    dimensions.height > 0;

  useEffect(() => {
    const controller = new AbortController();

    getBookArtwork(book.id, controller.signal)
      .then((artwork) => {
        if (artwork) {
          setSource(artwork.source);
          setHasUpload(artwork.source === "upload");
          setPreviewRevision(artwork.artworkKey);
          setPage(artwork.sourcePage);
          setMode(artwork.cropMode);

          setCrop({
            x: artwork.x,
            y: artwork.y,
            width: artwork.width,
            height: artwork.height,
          });
        }
      })
      .catch((err) => {
        if (!controller.signal.aborted) {
          setError(String(err));
        }
      })
      .finally(() => {
        if (!controller.signal.aborted) {
          setLoading(false);
        }
      });

    return () => controller.abort();
  }, [book.id]);

  /** Applies a dimension-aware crop preset locally. */
  function selectPreset(nextMode: ArtworkMode) {
    if (!ready || saving) return;

    setJustSaved(false); setMode(nextMode);
    setMessage("");

    setCrop(
      suggestCrop(
        dimensions.width,
        dimensions.height,
        nextMode
      )
    );
  }

  /** Updates manual crop coordinates within image bounds. */
  function updateCrop(next: CropRectangle) {
    setJustSaved(false); setMode("custom");
    setMessage("");
    setCrop(constrainCrop(next));
  }

  /** Begins dragging the selected crop region. */
  function startDrag(
    event: PointerEvent<HTMLDivElement>
  ) {
    if (!ready || saving) return;

    event.preventDefault();

    event.currentTarget.setPointerCapture(
      event.pointerId
    );

    dragRef.current = {
      x: event.clientX,
      y: event.clientY,
      crop: { ...crop },
    };
  }

  /** Moves the crop using normalized image coordinates. */
  function drag(
    event: PointerEvent<HTMLDivElement>
  ) {
    const start = dragRef.current;
    const image = imageRef.current;

    if (!start || !image) return;

    const bounds = image.getBoundingClientRect();

    if (!bounds.width || !bounds.height) return;

    setJustSaved(false); setMode("custom");
    setMessage("");

    setCrop(
      moveCrop(
        start.crop,
        (event.clientX - start.x) / bounds.width,
        (event.clientY - start.y) / bounds.height
      )
    );
  }

  /** Ends the current pointer drag. */
  function endDrag() {
    dragRef.current = null;
  }

  /** Changes the source page and clears obsolete dimensions. */
  function changePage(next: number) {
    if (!Number.isInteger(next) || next < 1) return;

    if (book.pageCount > 0 && next > book.pageCount) {
      return;
    }

    setDimensions({ width: 0, height: 0 });
    setMode("original");
    setCrop({ ...FULL_CROP });
    setError("");
    setMessage("");
    setPage(next);
  }

  /** Saves the selected artwork without modifying the archive. */
  async function save() {
    if (!ready || saving) return;

    setJustSaved(false); setSaving(true);
    setError("");
    setMessage("");

    try {
      const result = await saveBookArtwork(book.id, {
        source,
        mode,
        sourcePage: page,
        crop,
      });

      setCrop({
        x: result.x,
        y: result.y,
        width: result.width,
        height: result.height,
      });

      setHasUpload(result.source === "upload");
      invalidateArtwork(book.id);
      setJustSaved(true);
      onSaved();
    } catch (err) {
      setError(String(err));
    } finally {
      setSaving(false);
    }
  }

  /** Removes the override and restores automatic artwork. */
  async function reset() {
    if (saving) return;

    setJustSaved(false); setSaving(true);
    setError("");
    setMessage("");

    try {
      await resetBookArtwork(book.id);

      if (page !== 1 || source !== "archive") {
        setDimensions({ width: 0, height: 0 });
      }

      setSource("archive");
      setHasUpload(false);
      setPreviewRevision("");
      setPage(1);
      setMode("original");
      setCrop({ ...FULL_CROP });
      invalidateArtwork(book.id);
      setMessage("Original artwork restored.");
      onSaved();
    } catch (err) {
      setError(String(err));
    } finally {
      setSaving(false);
    }
  }

  /** Switches the preview between archive and uploaded artwork. */
  function changeSource(next: "archive" | "upload") {
    if (saving || next === source) return;

    if (next === "upload" && !hasUpload) return;

    setDimensions({ width: 0, height: 0 });
    setSource(next);
    setPage(1);
    setMode("original");
    setCrop({ ...FULL_CROP });
    setError("");
    setMessage("");
  }

  /** Uploads and applies a validated replacement cover. */
  async function upload(file: File) {
    if (saving) return;

    setJustSaved(false); setSaving(true);
    setError("");
    setMessage("");

    try {
      const result = await uploadBookArtwork(book.id, file);

      setDimensions({ width: 0, height: 0 });
      setSource("upload");
      setHasUpload(true);
      setPage(1);
      setMode(result.cropMode);
      setPreviewRevision(
        `${result.artworkKey}-${Date.now()}`
      );

      setCrop({
        x: result.x,
        y: result.y,
        width: result.width,
        height: result.height,
      });

      invalidateArtwork(book.id);
      setMessage("Replacement artwork saved.");
      onSaved();
    } catch (err) {
      setError(String(err));
    } finally {
      setSaving(false);
    }
  }

  const previewRatio = ready
    ? (dimensions.width * crop.width) /
      (dimensions.height * crop.height)
    : 2 / 3;

  if (loading) {
    return <p>Loading artwork settings...</p>;
  }

  return (
    <section className="artwork-editor" aria-busy={saving}>
      <div className="artwork-source-toolbar">
        <div className="artwork-source-switch">
          <button
            type="button"
            className={source === "archive" ? "active" : ""}
            disabled={saving}
            onClick={() => changeSource("archive")}
          >
            Archive
          </button>

          <button
            type="button"
            className={source === "upload" ? "active" : ""}
            disabled={saving || !hasUpload}
            onClick={() => changeSource("upload")}
          >
            Uploaded image
          </button>
        </div>

        <input
          ref={uploadRef}
          type="file"
          accept="image/jpeg,image/png,image/webp,image/bmp,image/gif"
          hidden
          disabled={saving}
          onChange={event => {
            const file = event.currentTarget.files?.[0];
            event.currentTarget.value = "";

            if (file) void upload(file);
          }}
        />

        <button
          type="button"
          className="artwork-upload-button"
          disabled={saving}
          title="Upload and apply replacement artwork"
          onClick={() => uploadRef.current?.click()}
        >
          <svg
            width="16"
            height="16"
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth="1.8"
            strokeLinecap="round"
            strokeLinejoin="round"
            aria-hidden="true"
          >
            <path d="M12 16V3M7 8l5-5 5 5" />
            <path d="M4 16v5h16v-5" />
          </svg>
          Upload image
        </button>
      </div>

      <div className="artwork-toolbar">
        <div className="artwork-presets">
          {PRESETS.map((preset) => (
            <button
              key={preset.value}
              type="button"
              className={mode === preset.value
                ? "active"
                : ""}
              disabled={!ready || saving}
              onClick={() => selectPreset(preset.value)}
            >
              {preset.label}
            </button>
          ))}
        </div>

        <div className="artwork-page-controls">
          <span>Source page</span>
          <button
            type="button"
            disabled={source === "upload" || page <= 1 || saving}
            onClick={() => changePage(page - 1)}
          >
            -
          </button>
          <span>{page}</span>
          <button
            type="button"
            disabled={
              source === "upload" ||
              saving ||
              (book.pageCount > 0 &&
                page >= book.pageCount)
            }
            onClick={() => changePage(page + 1)}
          >
            +
          </button>
        </div>
      </div>

      <div className="artwork-workspace">
        <div className="artwork-source-panel">
          <h4>
            {source === "upload"
              ? "Uploaded artwork"
              : "Original artwork"}
          </h4>

          <div className="artwork-source-image">
            <img
              key={sourceUrl}
              ref={imageRef}
              src={sourceUrl}
              alt="Original cover artwork"
              draggable={false}
              onLoad={(event) => {
                setDimensions({
                  width: event.currentTarget.naturalWidth,
                  height: event.currentTarget.naturalHeight,
                });
              }}
              onError={() => {
                setDimensions({ width: 0, height: 0 });
                setError("Unable to load source artwork.");
              }}
            />

            {ready && (
              <div
                className="artwork-selection"
                style={{
                  left: `${crop.x * 100}%`,
                  top: `${crop.y * 100}%`,
                  width: `${crop.width * 100}%`,
                  height: `${crop.height * 100}%`,
                }}
                onPointerDown={startDrag}
                onPointerMove={drag}
                onPointerUp={endDrag}
                onPointerCancel={endDrag}
                onLostPointerCapture={endDrag}
              />
            )}
          </div>

          {ready && (
            <small>
              {dimensions.width} x {dimensions.height} px
            </small>
          )}
        </div>

        <div className="artwork-preview-panel">
          <h4>Live preview</h4>

          <div className="artwork-preview-card">
            {ready && (
              <div
                className="artwork-preview-image"
                style={{ aspectRatio: previewRatio }}
              >
                <img
                  src={sourceUrl}
                  alt="Cropped cover preview"
                  draggable={false}
                  style={{
                    width: `${100 / crop.width}%`,
                    height: `${100 / crop.height}%`,
                    left: `${-100 * crop.x / crop.width}%`,
                    top: `${-100 * crop.y / crop.height}%`,
                  }}
                />
              </div>
            )}
          </div>
        </div>
      </div>

      <div className="artwork-adjustments">
        {(["width", "height", "x", "y"] as const)
          .map((field) => (
            <label key={field}>
              <span>
                {field.toUpperCase()}:
                {" "}
                {Math.round(crop[field] * 100)}%
              </span>

              <input
                type="range"
                min={
                  field === "width" ||
                  field === "height" ? 0.01 : 0
                }
                max={
                  field === "x" ? 1 - crop.width :
                  field === "y" ? 1 - crop.height : 1
                }
                step="0.001"
                value={crop[field]}
                disabled={!ready || saving}
                onChange={(event) =>
                  updateCrop({
                    ...crop,
                    [field]: Number(event.target.value),
                  })
                }
              />
            </label>
          ))}
      </div>

      <p className="artwork-hint">
        Drag the selection or adjust its dimensions.
        Smart Crop suggests a region based on image size.
        Uploading an image immediately replaces the current cover.
        Your original archive will not be modified.
      </p>

      {error && (
        <p className="metadata-error" role="alert">
          {error}
        </p>
      )}

      {message && (
        <p className="artwork-message" role="status">
          {message}
        </p>
      )}

      <div className="artwork-footer">
        <button
          type="button"
          disabled={saving}
          onClick={reset}
        >
          Restore original
        </button>

        <button
          type="button"
          className={`artwork-save ${justSaved ? "artwork-saved" : ""}`}
          disabled={!ready || saving}
          onClick={save}
        >
          {saving
            ? "Saving..."
            : justSaved
              ? <>&#10003; Saved</>
              : "Save artwork"}
        </button>
      </div>
    </section>
  );
}
