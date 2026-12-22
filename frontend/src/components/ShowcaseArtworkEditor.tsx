import { useEffect, useRef, useState } from "react";
import type { PointerEvent } from "react";

import {
  artworkPreviewUrl,
  getShowcaseCandidates,
  showcaseFingerprint,
  showcaseUploadPreviewUrl,
  saveShowcaseArtwork,
  uploadShowcaseArtwork,
  resetShowcaseArtwork,
  type Book,
  type CropRectangle,
  type ShowcaseArtwork,
  type ShowcaseCandidate,
  type ShowcaseSurface,
} from "../lib/api";

import { isAdministrator } from "../lib/authSession";

import {
  suggestWraparound,
  type JacketLayout,
} from "../lib/showcaseCrop";
import { useShowcaseImage } from "../hooks/useShowcaseImage";
import { SHOWCASE_PREVIEW_LIMIT } from "../lib/showcaseImageLoader";

import { FULL_CROP } from "../lib/artworkCrop";

import {
  constrainShowcaseCrop,
  moveShowcaseCrop,
  minimumCropDimension,
  isShowcaseDraftDirty,
  type ShowcaseDraft,
} from "../lib/showcaseEditor";

type Props = {
  book: Book;
  artwork: ShowcaseArtwork[];
  onSaved: (items: ShowcaseArtwork[]) => void;
  onBusy: (busy: boolean) => void;
  onDirty: (dirty: boolean) => void;
};

const surfaces: ShowcaseSurface[] = [
  "front", "spine", "back",
];

const labels = {
  front: "Front cover",
  spine: "Spine",
  back: "Back cover",
};

export function ShowcaseArtworkEditor(props: Props) {
  const [surface, setSurface] =
    useState<ShowcaseSurface>("front");

  const [busy, setBusy] = useState(false);
  const [dirty, setDirty] = useState(false);

  if (!isAdministrator()) return null;

  return (
    <section className="artwork-editor showcase-artwork-editor">
      <h3>Showcase artwork</h3>

      <div className="artwork-presets">
        {surfaces.map(item => (
          <button
            key={item}
            type="button"
            disabled={busy}
            aria-pressed={surface === item}
            className={surface === item ? "active" : ""}
            onClick={() => {
              if (item === surface) return;

              if (!dirty || window.confirm(
                "Switch surface? Unsaved crop adjustments will be discarded."
              )) {
                setSurface(item);
              }
            }}
          >
            {labels[item]}
            {props.artwork.some(a => a.surface === item)
              ? " (Assigned)"
              : ""}
          </button>
        ))}
      </div>

      <SurfaceEditor
        key={`${props.book.id}:${props.book.modified}:${props.book.size}:${surface}`}
        {...props}
        surface={surface}
        onDirty={value => {
          setDirty(value);
          props.onDirty(value);
        }}
        onBusy={value => {
          setBusy(value);
          props.onBusy(value);
        }}
      />
    </section>
  );
}

function SurfaceEditor({
  book,
  artwork,
  surface,
  onSaved,
  onBusy,
  onDirty,
}: Props & {
  surface: ShowcaseSurface;
  onBusy: (busy: boolean) => void;
}) {
  const assigned = artwork.find(a => a.surface === surface);

  const defaultPage =
    surface === "back" ? Math.max(1, book.pageCount) : 1;

  const [source, setSource] =
    useState<"archive" | "upload">(
      assigned?.source ?? "archive"
    );

  const [page, setPage] = useState(
    assigned?.sourcePage ??
      (surface === "back" ? Math.max(1, book.pageCount) : 1)
  );

  const [pageInput, setPageInput] = useState(String(page));

  const [crop, setCrop] = useState<CropRectangle>(
    assigned ? {
      x: assigned.x,
      y: assigned.y,
      width: assigned.width,
      height: assigned.height,
    } : { ...FULL_CROP }
  );

  const [dimensions, setDimensions] = useState({
    url: "",
    width: 0,
    height: 0,
  });

  const [candidates, setCandidates] =
    useState<ShowcaseCandidate[]>([]);

  const [jacketLayout, setJacketLayout] =
    useState<JacketLayout>("back-spine-front");

  const [coverRatio, setCoverRatio] = useState(2 / 3);

  const [scanning, setScanning] = useState(false);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");
  const [message, setMessage] = useState("");

  const operation = useRef<AbortController | null>(null);
  const discovery = useRef<AbortController | null>(null);
  const uploadRef = useRef<HTMLInputElement>(null);
  const imageRef = useRef<HTMLImageElement>(null);

  const dragRef = useRef<{
    pointerId: number;
    x: number;
    y: number;
    crop: CropRectangle;
  } | null>(null);

  useEffect(() => {
    return () => {
      operation.current?.abort();
      discovery.current?.abort();
    };
  }, []);

  const baseline: ShowcaseDraft = {
    source: assigned?.source ?? "archive",
    sourcePage: assigned?.sourcePage ?? defaultPage,
    crop: assigned ? {
      x: assigned.x,
      y: assigned.y,
      width: assigned.width,
      height: assigned.height,
    } : FULL_CROP,
  };

  const dirty = isShowcaseDraftDirty({
    source,
    sourcePage: page,
    crop,
  }, baseline) || (
    source === "archive" &&
    pageInput !== String(page)
  );

  useEffect(() => {
    onDirty(dirty);
  }, [dirty, onDirty]);

  const fingerprint = showcaseFingerprint(book);

  const path = source === "upload"
    ? showcaseUploadPreviewUrl(
        book.id,
        surface,
        fingerprint,
        assigned
          ? `${assigned.artworkKey}-${assigned.revision}`
          : ""
      )
    : artworkPreviewUrl(book.id, page, "archive");

  const preview = useShowcaseImage(
    path, SHOWCASE_PREVIEW_LIMIT
  );

  const ready =
    preview.status === "ready" &&
    dimensions.url === preview.url &&
    dimensions.width > 0 &&
    dimensions.height > 0;

  function changePage(next: number) {
    if (
      saving ||
      !Number.isSafeInteger(next) ||
      next < 1 ||
      (book.pageCount > 0 && next > book.pageCount)
    ) return;

    setSource("archive");
    setPage(next);
    setPageInput(String(next));
    setCrop({ ...FULL_CROP });
    setError("");
    setMessage("");
  }

  function updateCrop(next: CropRectangle) {
    setCrop(constrainShowcaseCrop(
      next, dimensions.width, dimensions.height
    ));
    setMessage("");
  }

  async function discover() {
    if (discovery.current || saving) return;

    const controller = new AbortController();
    discovery.current = controller;

    setScanning(true);
    onBusy(true);
    setError("");
    setMessage("");

    try {
      const result = await getShowcaseCandidates(
        book.id, controller.signal
      );

      if (controller.signal.aborted) return;

      if (
        result.sourceModified !== fingerprint.sourceModified ||
        result.sourceSize !== fingerprint.sourceSize
      ) {
        throw new Error(
          "Archive changed. Reopen the showcase."
        );
      }

      if (!Array.isArray(result.candidates)) {
        throw new Error("Invalid candidate response.");
      }

      setCandidates(result.candidates);

      setMessage(result.candidates.length
        ? "Review the suggested artwork before saving."
        : "No named artwork found. Select an archive page manually."
      );
    } catch (err) {
      if (!controller.signal.aborted) {
        setError(String(err));
      }
    } finally {
      if (!controller.signal.aborted) {
        discovery.current = null;
        setScanning(false);
        onBusy(false);
      }
    }
  }

  async function mutate(
    action: (
      signal: AbortSignal
    ) => Promise<ShowcaseArtwork[]>,
    success: string,
    after?: (items: ShowcaseArtwork[]) => void
  ) {
    if (
      operation.current ||
      discovery.current ||
      !isAdministrator()
    ) return;

    const controller = new AbortController();
    operation.current = controller;

    setSaving(true);
    onBusy(true);
    setError("");
    setMessage("");

    try {
      const items = await action(controller.signal);

      if (controller.signal.aborted) return;

      if (!Array.isArray(items)) {
        throw new Error("Invalid artwork response.");
      }

      after?.(items);
      onSaved(items);
      setMessage(success);
    } catch (err) {
      if (!controller.signal.aborted) {
        setError(String(err));
      }
    } finally {
      if (!controller.signal.aborted) {
        operation.current = null;
        setSaving(false);
        onBusy(false);
      }
    }
  }

  function save() {
    if (!ready || saving || scanning) return;

    if (source === "archive" && pageInput !== String(page)) {
      setError("Select Go to load the entered page before saving.");
      return;
    }

    void mutate(
      signal => saveShowcaseArtwork(
        book.id, surface, {
          ...fingerprint,
          source,
          sourcePage: source === "upload" ? 1 : page,
          crop,
        }, signal
      ),
      `${labels[surface]} artwork saved.`
    );
  }

  function upload(file: File) {
    if ((assigned || dirty) && !window.confirm(
      "Apply this uploaded image immediately? Existing artwork and unsaved adjustments for this surface will be replaced."
    )) return;
    void mutate(
      signal => uploadShowcaseArtwork(
        book.id, surface, fingerprint, file, signal
      ),
      "Uploaded artwork saved. You can now adjust its crop.",
      items => {
        const item = items.find(a => a.surface === surface);

        setSource("upload");
        setPage(1);
        setPageInput("1");

        setCrop(item ? {
          x: item.x,
          y: item.y,
          width: item.width,
          height: item.height,
        } : { ...FULL_CROP });
      }
    );
  }

  function reset() {
    if (!window.confirm(
      "Restore the default presentation for this surface?"
    )) return;
    void mutate(
      signal => resetShowcaseArtwork(
        book.id, surface, fingerprint, signal
      ),
      "Default presentation restored.",
      () => {
        setSource("archive");
        setPage(defaultPage);
        setPageInput(String(defaultPage));
        setCrop({ ...FULL_CROP });
      }
    );
  }

  function startDrag(event: PointerEvent<HTMLDivElement>) {
    if (!ready || saving || scanning || dragRef.current) return;
    if (event.button !== 0) return;

    event.preventDefault();
    event.currentTarget.setPointerCapture(event.pointerId);

    dragRef.current = {
      pointerId: event.pointerId,
      x: event.clientX,
      y: event.clientY,
      crop: { ...crop },
    };
  }

  function drag(event: PointerEvent<HTMLDivElement>) {
    const start = dragRef.current;
    const bounds = imageRef.current?.getBoundingClientRect();

    if (
      !start ||
      start.pointerId !== event.pointerId ||
      !bounds?.width ||
      !bounds.height ||
      scanning ||
      saving
    ) return;

    updateCrop(moveShowcaseCrop(
      start.crop,
      (event.clientX - start.x) / bounds.width,
      (event.clientY - start.y) / bounds.height,
      dimensions.width,
      dimensions.height
    ));
  }

  function endDrag(event: PointerEvent<HTMLDivElement>) {
    if (dragRef.current?.pointerId === event.pointerId) {
      dragRef.current = null;
    }
  }

  const disabled = saving || scanning;

  const jacket = ready
    ? suggestWraparound(
        dimensions.width,
        dimensions.height,
        coverRatio,
        jacketLayout
      )
    : null;

  const relevantCandidates = candidates.filter(
    item =>
      item.surface === surface ||
      item.surface === "wraparound" ||
      item.surface === "unspecified"
  );

  return (
    <div className="showcase-surface-editor" aria-busy={disabled}>
      <div className="showcase-editor-content">
      <div className="artwork-source-toolbar">
        <div className="artwork-source-switch">
          <button
            type="button"
            disabled={disabled}
            className={source === "archive" ? "active" : ""}
            onClick={() => {
              if (source !== "archive") changePage(page);
            }}
          >
            Archive
          </button>

          <button
            type="button"
            disabled={disabled || assigned?.source !== "upload"}
            className={source === "upload" ? "active" : ""}
            onClick={() => {
              if (source === "upload") return;

              setSource("upload");
              setCrop(assigned ? {
                x: assigned.x,
                y: assigned.y,
                width: assigned.width,
                height: assigned.height,
              } : { ...FULL_CROP });
              setMessage("");
            }}
          >
            Uploaded original
          </button>
        </div>

        <input
          ref={uploadRef}
          type="file"
          hidden
          disabled={disabled}
          accept="image/jpeg,image/png,image/webp,image/bmp,image/gif"
          onChange={event => {
            const file = event.currentTarget.files?.[0];
            event.currentTarget.value = "";
            if (file) upload(file);
          }}
        />

        <button
          type="button"
          disabled={disabled}
          onClick={() => uploadRef.current?.click()}
        >
          Upload and apply image
        </button>
      </div>

      <div className="artwork-toolbar">
        <button
          type="button"
          disabled={disabled}
          onClick={() => void discover()}
        >
          {scanning ? "Finding artwork..." : "Find artwork"}
        </button>

        <div className="artwork-page-controls">
          <button
            type="button"
            disabled={disabled || source === "upload" || page <= 1}
            onClick={() => changePage(page - 1)}
          >
            -
          </button>

          <input
            aria-label="Archive source page"
            type="number"
            min={1}
            max={book.pageCount || undefined}
            value={pageInput}
            disabled={disabled || source === "upload"}
            onChange={event => setPageInput(event.target.value)}
            onKeyDown={event => {
              if (event.key === "Enter") {
                changePage(Number(pageInput));
              }
            }}
          />

          <button
            type="button"
            disabled={disabled || source === "upload"}
            onClick={() => changePage(Number(pageInput))}
          >
            Go
          </button>

          <button
            type="button"
            disabled={
              disabled ||
              source === "upload" ||
              (book.pageCount > 0 && page >= book.pageCount)
            }
            onClick={() => changePage(page + 1)}
          >
            +
          </button>
        </div>
      </div>

      {relevantCandidates.length > 0 && (
        <div className="showcase-candidate-list">
          <h4>Suggested artwork</h4>

          {relevantCandidates.map(item => (
            <button
              key={`${item.surface}:${item.sourcePage}`}
              type="button"
              disabled={disabled}
              onClick={() => changePage(item.sourcePage)}
            >
              <strong>Page {item.sourcePage}</strong>
              {" - "}{item.filename}
              <small>
                {" "}{item.surface} / {item.evidence}
                {" - Review required"}
              </small>
            </button>
          ))}
        </div>
      )}

      <div className="artwork-workspace">
        <div className="artwork-source-panel">
          <h4>Original artwork</h4>

          {preview.status === "loading" && (
            <p role="status">Loading source image...</p>
          )}

          {preview.status === "error" && (
            <div role="alert">
              <p>{preview.error}</p>
              <button type="button" onClick={preview.retry}>
                Retry preview
              </button>
            </div>
          )}

          {preview.status === "ready" && (
            <div className="artwork-source-image">
              <img
                key={preview.url}
                ref={imageRef}
                src={preview.url}
                alt="Original showcase artwork"
                draggable={false}
                onLoad={event => {
                  setDimensions({
                    url: preview.url,
                    width: event.currentTarget.naturalWidth,
                    height: event.currentTarget.naturalHeight,
                  });
                }}
                onError={() => {
                  setDimensions({ url: "", width: 0, height: 0 });
                  setError("Unable to decode source image.");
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
                    touchAction: "none",
                  }}
                  onPointerDown={startDrag}
                  onPointerMove={drag}
                  onPointerUp={endDrag}
                  onPointerCancel={endDrag}
                  onLostPointerCapture={endDrag}
                />
              )}
            </div>
          )}

          {ready && (
            <small>
              {dimensions.width} x {dimensions.height} px
            </small>
          )}
        </div>

        <div className="artwork-preview-panel">
          <h4>{labels[surface]} preview</h4>

          <div
            className="artwork-preview-card"
            data-surface={surface}
          >
            {ready && (
              <div
                className="artwork-preview-image"
                style={{
                  aspectRatio:
                    (dimensions.width * crop.width) /
                    (dimensions.height * crop.height),
                  width: `${Math.min(
                    180,
                    200 * dimensions.width * crop.width /
                      (dimensions.height * crop.height)
                  )}px`,
                }}
              >
                <img
                  src={preview.url}
                  alt={`Cropped ${labels[surface]} preview`}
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

      <details className="showcase-editor-details">
        <summary>Wraparound jacket</summary>
        <div className="showcase-jacket-tools">

        <label>
          Panel order
          <select
            value={jacketLayout}
            disabled={disabled}
            onChange={event =>
              setJacketLayout(event.target.value as JacketLayout)
            }
          >
            <option value="back-spine-front">
              Back / Spine / Front
            </option>
            <option value="front-spine-back">
              Front / Spine / Back
            </option>
          </select>
        </label>

        <label>
          Cover width-to-height ratio: {coverRatio.toFixed(2)}
          <input
            type="range"
            min="0.45"
            max="1.5"
            step="0.005"
            value={coverRatio}
            disabled={disabled}
            onChange={event =>
              setCoverRatio(Number(event.target.value))
            }
          />
        </label>

        <button
          type="button"
          disabled={!jacket || disabled}
          onClick={() => {
            if (jacket) updateCrop(jacket[surface]);
          }}
        >
          Suggest {labels[surface].toLowerCase()} crop
        </button>

        <small>
          {jacket
            ? "Estimated jacket boundaries. Review and adjust before saving."
            : "No plausible three-panel jacket at the selected proportions."}
        </small>
      </div>

      </details>

      <details className="showcase-editor-details">
        <summary>Advanced crop adjustments</summary>
        <div className="artwork-adjustments">
        {(["width", "height", "x", "y"] as const).map(field => (
          <label key={field}>
            <span>
              {field.toUpperCase()}: {(crop[field] * 100).toFixed(2)}%
            </span>

            <input
              type="range"
              min={
                field === "width"
                  ? minimumCropDimension(dimensions.width)
                  : field === "height"
                    ? minimumCropDimension(dimensions.height)
                    : 0
              }
              max={
                field === "x" ? 1 - crop.width :
                field === "y" ? 1 - crop.height : 1
              }
              step="any"
              value={crop[field]}
              disabled={!ready || disabled}
              onChange={event => updateCrop({
                ...crop,
                [field]: Number(event.target.value),
              })}
            />
          </label>
        ))}
      </div>

      <button
        type="button"
        disabled={!ready || disabled}
        onClick={() => updateCrop({ ...FULL_CROP })}
      >
        Select entire image
      </button>

      </details>

      <p className="artwork-hint">
        Select an archive page or upload an original image.
        Drag the crop or adjust its dimensions.
        Uploading immediately replaces this surface.
        The library cover and original archive are not modified.
      </p>

      </div>

      <div className="showcase-editor-actions">
      {error && <p role="alert" className="metadata-error">{error}</p>}
      {message && <p role="status" className="artwork-message">{message}</p>}

      {dirty && (
        <p className="artwork-hint" role="status">
          Unsaved artwork adjustments
        </p>
      )}

      <div className="artwork-footer">
        <button
          type="button"
          disabled={disabled || !assigned}
          onClick={reset}
        >
          Restore default
        </button>

        <button
          type="button"
          className="artwork-save"
          disabled={!ready || disabled}
          onClick={save}
        >
          {saving ? "Saving..." : `Save ${labels[surface].toLowerCase()}`}
        </button>
      </div>
      </div>
    </div>
  );
}