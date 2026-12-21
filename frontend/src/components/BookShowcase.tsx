import {
  useEffect,
  useRef,
  useState,
  type CSSProperties,
} from "react";

import {
  getShowcaseArtwork,
  showcaseImageUrl,
  type Book,
  type ShowcaseArtwork,
  type ShowcaseSurface,
} from "../lib/api";

import { useShowcaseImage } from "../hooks/useShowcaseImage";
import { useCover } from "../hooks/useCover";

import {
  getBookGeometry,
  getShowcaseFit,
  DEFAULT_SHOWCASE_VIEW,
  nearestRotation,
  matchesShowcasePreset,
  getPinchZoom,

  limitZoom,
  type BookBinding,
} from "../lib/bookShowcaseGeometry";

import {
  DEFAULT_SHOWCASE_PALETTE,
  paletteFromCover,
} from "../lib/showcasePalette";

import { isAdministrator } from "../lib/authSession";
import { ShowcaseArtworkEditor } from "./ShowcaseArtworkEditor";

import "../showcase.css";

export default function BookShowcase({ book }: { book: Book }) {
  return (
    <ShowcaseModel
      key={`${book.id}:${book.modified}:${book.size}`}
      book={book}
    />
  );
}

function ShowcaseModel({ book }: { book: Book }) {
  const root = useRef<HTMLDivElement>(null);
  const stage = useRef<HTMLDivElement>(null);

  const [stageSize, setStageSize] = useState({
    width: 0,
    height: 0,
  });

  useEffect(() => {
    const element = stage.current;
    if (!element) return;

    function measure() {
      if (!element) return;

      const width = element.clientWidth;
      const height = element.clientHeight;

      if (width <= 0 || height <= 0) return;

      setStageSize(current =>
        current.width === width && current.height === height
          ? current
          : { width, height }
      );
    }

    measure();

    if (typeof ResizeObserver === "undefined") {
      window.addEventListener("resize", measure);
      return () => window.removeEventListener("resize", measure);
    }

    const observer = new ResizeObserver(measure);
    observer.observe(element);

    return () => observer.disconnect();
  }, []);

  const cover = useCover(
    book.id,
    book.modified,
    book.size,
    true
  );

  const [binding, setBinding] = useState<BookBinding>(
    book.pageCount >= 300 ? "hardcover" : "paperback"
  );

  const [artwork, setArtwork] = useState<ShowcaseArtwork[]>([]);
  const [artworkError, setArtworkError] = useState("");
  const [artworkLoading, setArtworkLoading] = useState(true);
  const [artworkReload, setArtworkReload] = useState(0);
  const [editorOpen, setEditorOpen] = useState(false);
  const [editorBusy, setEditorBusy] = useState(false);
  const [editorDirty, setEditorDirty] = useState(false);
  const [failedTextures, setFailedTextures] = useState<string[]>([]);

  useEffect(() => {
    const controller = new AbortController();

    setArtworkLoading(true);
    setArtworkError("");

    void getShowcaseArtwork(
      book.id, controller.signal
    ).then(items => {
      if (controller.signal.aborted) return;

      if (!Array.isArray(items)) {
        throw new Error("Invalid showcase artwork response.");
      }

      setArtwork(items);
      setFailedTextures([]);
    }).catch(error => {
      if (controller.signal.aborted) return;

      setArtworkError(
        error instanceof Error
          ? error.message
          : "Unable to retrieve showcase artwork."
      );
    }).finally(() => {
      if (!controller.signal.aborted) {
        setArtworkLoading(false);
      }
    });

    return () => controller.abort();
  }, [book.id, book.modified, book.size, artworkReload]);

  function texturePath(surface: ShowcaseSurface) {
    const item = artwork.find(
      entry => entry.surface === surface
    );

    return item ? showcaseImageUrl(book.id, item) : "";
  }

  const frontTexture = useShowcaseImage(texturePath("front"));
  const spineTexture = useShowcaseImage(texturePath("spine"));
  const backTexture = useShowcaseImage(texturePath("back"));

  const authenticFront =
    frontTexture.status === "ready" &&
    !failedTextures.includes(frontTexture.url);

  const authenticSpine =
    spineTexture.status === "ready" &&
    !failedTextures.includes(spineTexture.url);

  const authenticBack =
    backTexture.status === "ready" &&
    !failedTextures.includes(backTexture.url);

  function rejectTexture(url: string) {
    setFailedTextures(current =>
      current.includes(url) ? current : [...current, url]
    );
  }

  const [aspectRatio, setAspectRatio] = useState(2 / 3);

  const [spineDimensions, setSpineDimensions] = useState({
    url: "",
    ratio: 0,
  });
  const [palette, setPalette] = useState(DEFAULT_SHOWCASE_PALETTE);
  const [view, setView] = useState({ ...DEFAULT_SHOWCASE_VIEW });
  const [dragging, setDragging] = useState(false);
  const [fullscreen, setFullscreen] = useState(false);
  const [museumMode, setMuseumMode] = useState(false);
  const [autoRotate, setAutoRotate] = useState(false);

  useEffect(() => {
    if (!autoRotate || dragging || editorOpen) return;

    const motion = window.matchMedia(
      "(prefers-reduced-motion: reduce)"
    );

    if (motion.matches) {
      setAutoRotate(false);
      return;
    }

    let frame = 0;
    let previous = 0;

    function stopForMotion() {
      if (motion.matches) setAutoRotate(false);
    }

    function animate(now: number) {
      if (previous && !document.hidden) {
        const elapsed = Math.min(now - previous, 50);

        setView(current => ({
          ...current,
          y: current.y + elapsed * 0.012,
        }));
      }

      previous = now;
      frame = requestAnimationFrame(animate);
    }

    function handleVisibility() {
      previous = 0;
    }

    motion.addEventListener("change", stopForMotion);
    document.addEventListener(
      "visibilitychange", handleVisibility
    );

    frame = requestAnimationFrame(animate);

    return () => {
      cancelAnimationFrame(frame);
      motion.removeEventListener("change", stopForMotion);
      document.removeEventListener(
        "visibilitychange", handleVisibility
      );
    };
  }, [autoRotate, dragging, editorOpen]);

  function toggleMuseumMode() {
    if (editorOpen || editorBusy) return;

    setMuseumMode(current => !current);
    setAutoRotate(false);
  }

  function toggleAutoRotate() {
    if (editorOpen || dragging) return;

    if (window.matchMedia(
      "(prefers-reduced-motion: reduce)"
    ).matches) {
      setError("Automatic rotation is disabled by your reduced-motion preference.");
      return;
    }

    setError("");
    setAutoRotate(current => !current);
  }
  const [error, setError] = useState("");

  const pointers = useRef(
    new Map<number, { x: number; y: number }>()
  );

  function pointerDistance() {
    const [first, second] = [...pointers.current.values()];

    return first && second
      ? Math.hypot(
          second.x - first.x,
          second.y - first.y
        )
      : 0;
  }

  function releasePointer(pointerId: number) {
    pointers.current.delete(pointerId);
    setDragging(pointers.current.size > 0);
  }

  useEffect(() => {
    const element = stage.current;
    if (!element) return;

    function handleWheel(event: WheelEvent) {
      if (document.activeElement !== element) return;
      if (event.ctrlKey || event.metaKey) return;
      if (!event.deltaY) return;

      event.preventDefault();
      setAutoRotate(false);

      const amount = event.deltaY < 0 ? 0.08 : -0.08;

      setView(current => ({
        ...current,
        zoom: limitZoom(current.zoom + amount),
      }));
    }

    element.addEventListener(
      "wheel", handleWheel, { passive: false }
    );

    return () => {
      element.removeEventListener("wheel", handleWheel);
      pointers.current.clear();
    };
  }, []);

  const geometry = getBookGeometry(
    book.pageCount,
    binding,
    aspectRatio,
    authenticSpine &&
    spineDimensions.url === spineTexture.url
      ? spineDimensions.ratio
      : undefined
  );

  useEffect(() => {
    function updateFullscreen() {
      setFullscreen(document.fullscreenElement === root.current);
    }

    document.addEventListener(
      "fullscreenchange",
      updateFullscreen
    );

    return () => {
      document.removeEventListener(
        "fullscreenchange",
        updateFullscreen
      );
    };
  }, []);

  function rotate(x: number, y: number) {
    setAutoRotate(false);
    setView(current => ({
      ...current,
      x: current.x + x,
      y: current.y + y,
    }));
  }

  function zoom(amount: number) {
    setAutoRotate(false);
    setView(current => ({
      ...current,
      zoom: limitZoom(current.zoom + amount),
    }));
  }

  function preset(x: number, y: number) {
    setAutoRotate(false);
    setView(current => ({
      ...current,
      x: nearestRotation(current.x, x),
      y: nearestRotation(current.y, y),
    }));
  }

  async function toggleFullscreen() {
    setError("");

    try {
      if (document.fullscreenElement === root.current) {
        await document.exitFullscreen();
      } else if (root.current?.requestFullscreen) {
        await root.current.requestFullscreen();
      } else {
        setError("Fullscreen is unavailable on this device.");
      }
    } catch {
      setError("Unable to change fullscreen mode.");
    }
  }

  const fit = getShowcaseFit(
    geometry,
    stageSize.width,
    stageSize.height
  );

  const modelStyle = {
    "--binding-color": palette.primary,
    "--binding-dark": palette.dark,
    "--binding-highlight": palette.highlight,
    "--binding-text": palette.text,
    "--bw": `${geometry.width}px`,
    "--bh": `${geometry.height}px`,
    "--depth": `${geometry.depth}px`,
    "--page-depth": `${geometry.pageDepth}px`,
    "--board": `${geometry.boardThickness}px`,
    "--overhang": `${geometry.overhang}px`,
    transform: `scale(${fit * view.zoom}) rotateX(${view.x}deg) rotateY(${view.y}deg)`,
  } as CSSProperties;

  return (
    <div
      className={`native-showcase showcase-v10${museumMode ? " is-museum" : ""}${autoRotate ? " is-auto-rotating" : ""}`}
      ref={root}
      data-binding={binding}
    >
      <header className="showcase-header">
        <div>
          <small>HERMES SHOWCASE</small>
          <h3>{book.title}</h3>
          <p className="showcase-edition-meta">
            {book.pageCount > 0
              ? `${book.pageCount.toLocaleString()} archive pages`
              : "Page count unknown"}
            {" / "}
            {binding === "hardcover"
              ? "Hardcover presentation"
              : "Paperback presentation"}
          </p>
        </div>

        <label className="showcase-binding">
          Presentation
          <select
            value={binding}
            onChange={event =>
              setBinding(event.target.value as BookBinding)
            }
          >
            <option value="hardcover">Hardcover</option>
            <option value="paperback">Paperback</option>
          </select>
        </label>
      </header>

      <div
        className={`showcase-stage${dragging ? " is-dragging" : ""}`}
        ref={element => {
          stage.current = element;
          cover.containerRef.current = element;
        }}
        tabIndex={0}
        role="group"
        aria-label="Interactive book. Drag or use arrow keys to rotate. Pinch, scroll when focused, or use plus and minus to zoom. Home resets."
        onPointerDown={event => {
          if (event.button !== 0) return;
          if (pointers.current.size >= 2) return;
          if (pointers.current.has(event.pointerId)) return;

          event.currentTarget.focus({ preventScroll: true });
          event.currentTarget.setPointerCapture(event.pointerId);

          pointers.current.set(event.pointerId, {
            x: event.clientX,
            y: event.clientY,
          });

          setAutoRotate(false);
          setDragging(true);
        }}
        onPointerMove={event => {
          const previous = pointers.current.get(event.pointerId);
          if (!previous) return;

          const oldDistance = pointerDistance();

          pointers.current.set(event.pointerId, {
            x: event.clientX,
            y: event.clientY,
          });

          if (pointers.current.size === 2) {
            const newDistance = pointerDistance();

            setView(current => ({
              ...current,
              zoom: getPinchZoom(
                current.zoom,
                oldDistance,
                newDistance
              ),
            }));

            return;
          }

          const dx = event.clientX - previous.x;
          const dy = event.clientY - previous.y;

          setView(current => ({
            ...current,
            x: current.x - dy * 0.4,
            y: current.y + dx * 0.6,
          }));
        }}
        onPointerUp={event => releasePointer(event.pointerId)}
        onPointerCancel={event => releasePointer(event.pointerId)}
        onLostPointerCapture={event =>
          releasePointer(event.pointerId)
        }
        onKeyDown={event => {
          switch (event.key) {
            case "ArrowLeft": rotate(0, -15); break;
            case "ArrowRight": rotate(0, 15); break;
            case "ArrowUp": rotate(-10, 0); break;
            case "ArrowDown": rotate(10, 0); break;
            case "+":
            case "=": zoom(0.1); break;
            case "-": zoom(-0.1); break;
            case "Escape":
              setAutoRotate(false);
              setMuseumMode(false);
              break;
            case "Home":
              setAutoRotate(false);
              setView(current => ({
                x: nearestRotation(
                  current.x, DEFAULT_SHOWCASE_VIEW.x
                ),
                y: nearestRotation(
                  current.y, DEFAULT_SHOWCASE_VIEW.y
                ),
                zoom: DEFAULT_SHOWCASE_VIEW.zoom,
              }));
              break;
            default: return;
          }

          event.preventDefault();
        }}
      >
        <div className="showcase-shadow" aria-hidden="true" />

        <div className="showcase-book" style={modelStyle}>

          <div className="showcase-face showcase-front">
            {authenticFront ? (
              <img
                key={frontTexture.url}
                src={frontTexture.url}
                alt={`${book.title} assigned front artwork`}
                draggable={false}
                decoding="async"
                onError={() => rejectTexture(frontTexture.url)}
                onLoad={event => {
                  const image = event.currentTarget;
                  setPalette(paletteFromCover(image));

                  if (image.naturalHeight > 0) {
                    setAspectRatio(
                      image.naturalWidth / image.naturalHeight
                    );
                  }
                }}
              />
            ) : cover.state === "image" ? (
              <img
                src={cover.url}
                alt={`${book.title} library cover`}
                draggable={false}
                decoding="async"
                onError={cover.onImageError}
                onLoad={event => {
                  const image = event.currentTarget;
                  setPalette(paletteFromCover(image));

                  if (image.naturalHeight > 0) {
                    setAspectRatio(
                      image.naturalWidth / image.naturalHeight
                    );
                  }
                }}
              />
            ) : (
              <span className="showcase-cover-placeholder">
                <strong>{book.title}</strong>
                <small>
                  {cover.state === "pending"
                    ? "Preparing cover"
                    : "Cover unavailable"}
                </small>
              </span>
            )}
          </div>

          <div className={`showcase-face showcase-back${authenticBack ? " has-authentic-texture" : ""}`}>
            {authenticBack ? (
              <img
                key={backTexture.url}
                className="showcase-surface-texture"
                src={backTexture.url}
                alt={`${book.title} assigned back artwork`}
                draggable={false}
                decoding="async"
                onError={() => rejectTexture(backTexture.url)}
              />
            ) : (
              <>
            <small>HERMES COLLECTION</small>
            <strong>{book.title}</strong>
            <span>
              {book.pageCount > 0
                ? `${book.pageCount} archive pages`
                : "Page count unknown"}
            </span>
            <small>Generated presentation back</small>
              </>
            )}
          </div>

          <div className="showcase-inner-front" aria-hidden="true" />
          <div className="showcase-inner-back" aria-hidden="true" />

          <div className={`showcase-spine${authenticSpine ? " has-authentic-texture" : ""}`}>
            {authenticSpine ? (
              <img
                key={spineTexture.url}
                className="showcase-surface-texture"
                src={spineTexture.url}
                alt={`${book.title} assigned spine artwork`}
                draggable={false}
                decoding="async"
                onError={() => rejectTexture(spineTexture.url)}
                onLoad={event => {
                  const image = event.currentTarget;

                  if (image.naturalHeight > 0) {
                    setSpineDimensions({
                      url: spineTexture.url,
                      ratio:
                        image.naturalWidth / image.naturalHeight,
                    });
                  }
                }}
              />
            ) : (
              <>
            {geometry.depth >= 24 && (
              <div className="showcase-spine-emblem">
                {cover.state === "image" && (
                  <img
                    src={cover.url}
                    alt=""
                    draggable={false}
                  />
                )}
              </div>
            )}
            <span className="showcase-spine-title">
              {book.title}
            </span>
            {geometry.depth >= 24 && (
              <small className="showcase-spine-mark">
                HERMES
              </small>
            )}
              </>
            )}
          </div>

          <div className="showcase-edge" aria-hidden="true" />
          <div className="showcase-top" aria-hidden="true" />
          <div className="showcase-bottom" aria-hidden="true" />

          {["front", "back"].map(side =>
            ["top", "bottom", "left", "right"].map(edge => (
              <div
                key={`${side}-${edge}`}
                className={`showcase-board-edge board-${side} board-${edge}`}
                aria-hidden="true"
              />
            ))
          )}
        </div>
      </div>

      <div className="showcase-museum-toolbar">
        <button
          type="button"
          aria-pressed={museumMode}
          disabled={editorOpen || editorBusy}
          onClick={toggleMuseumMode}
        >
          {museumMode ? "Exit museum mode" : "Museum mode"}
        </button>

        <button
          type="button"
          aria-pressed={autoRotate}
          disabled={editorOpen || dragging}
          onClick={toggleAutoRotate}
        >
          {autoRotate ? "Pause rotation" : "Auto-rotate"}
        </button>

        <button
          type="button"
          onClick={() => void toggleFullscreen()}
        >
          {fullscreen ? "Exit fullscreen" : "Fullscreen"}
        </button>
      </div>

      <div className="showcase-presets">
        <button type="button" aria-pressed={matchesShowcasePreset(view, -8, -28)} onClick={() => preset(-8, -28)}>
          Perspective
        </button>
        <button type="button" aria-pressed={matchesShowcasePreset(view, 0, 0)} onClick={() => preset(0, 0)}>
          Front
        </button>
        <button type="button" aria-pressed={matchesShowcasePreset(view, 0, 90)} onClick={() => preset(0, 90)}>
          Spine
        </button>
        <button type="button" aria-pressed={matchesShowcasePreset(view, 0, 180)} onClick={() => preset(0, 180)}>
          Back
        </button>
        <button type="button" aria-pressed={matchesShowcasePreset(view, 0, -90)} onClick={() => preset(0, -90)}>
          Pages
        </button>

        <button type="button" aria-pressed={matchesShowcasePreset(view, -90, 0)} onClick={() => preset(-90, 0)}>
          Top
        </button>

        <button type="button" aria-pressed={matchesShowcasePreset(view, 90, 0)} onClick={() => preset(90, 0)}>
          Bottom
        </button>
      </div>

      <div className="showcase-controls">
        <button type="button" onClick={() => rotate(0, -30)}>
          Rotate left
        </button>
        <button type="button" onClick={() => rotate(0, 30)}>
          Rotate right
        </button>

        <button type="button" onClick={() => rotate(-30, 0)}>
          Tilt up
        </button>

        <button type="button" onClick={() => rotate(30, 0)}>
          Tilt down
        </button>
        <button
          type="button"
          aria-label="Zoom out"
          disabled={view.zoom <= 0.55}
          onClick={() => zoom(-0.1)}
        >
          -
        </button>

        <output aria-label="Zoom level">
          {Math.round(view.zoom * 100)}%
        </output>

        <button
          type="button"
          aria-label="Zoom in"
          disabled={view.zoom >= 1.65}
          onClick={() => zoom(0.1)}
        >
          +
        </button>

        <button
          type="button"
          onClick={() => {
            setAutoRotate(false);
            setView(current => ({
              x: nearestRotation(
                current.x, DEFAULT_SHOWCASE_VIEW.x
              ),
              y: nearestRotation(
                current.y, DEFAULT_SHOWCASE_VIEW.y
              ),
              zoom: DEFAULT_SHOWCASE_VIEW.zoom,
            }));
          }}
        >
          Reset
        </button>

      </div>

      {isAdministrator() && (
        <div className="showcase-editor-toolbar">
          <button
            type="button"
            aria-expanded={editorOpen}
            disabled={
              editorBusy ||
              artworkLoading ||
              Boolean(artworkError)
            }
            onClick={() => {
              if (
                editorOpen &&
                editorDirty &&
                !window.confirm(
                  "Close artwork editor? Unsaved crop adjustments will be discarded."
                )
              ) return;

              setAutoRotate(false);
              setEditorDirty(false);
              setEditorOpen(value => !value);
            }}
          >
            {editorOpen ? "Close artwork editor" : "Edit showcase artwork"}
          </button>
        </div>
      )}

      {editorOpen && isAdministrator() && (
        <ShowcaseArtworkEditor
          book={book}
          artwork={artwork}
          onBusy={setEditorBusy}
          onDirty={setEditorDirty}
          onSaved={items => {
            setArtwork(items);
            setFailedTextures([]);
            setArtworkError("");
          }}
        />
      )}

      <footer className="showcase-footer">
        <span>
          Drag to rotate. Pinch or scroll while focused to zoom.
        </span>

        <div className="showcase-artwork-indicators">
          <span data-assigned={authenticFront}>
            <strong>Front</strong>
            {authenticFront
              ? "Assigned artwork"
              : cover.state === "image"
                ? "Library cover"
                : "Unavailable"}
          </span>

          <span data-assigned={authenticSpine}>
            <strong>Spine</strong>
            {authenticSpine ? "Assigned artwork" : "Generated"}
          </span>

          <span data-assigned={authenticBack}>
            <strong>Back</strong>
            {authenticBack ? "Assigned artwork" : "Generated"}
          </span>
        </div>

        <span>
          Paper edges, binding and thickness are presentation estimates.
        </span>
      </footer>

      {artworkLoading && (
        <p className="showcase-artwork-status" role="status">
          Loading assigned artwork...
        </p>
      )}

      {(artworkError ||
        failedTextures.length > 0 ||
        [frontTexture, spineTexture, backTexture].some(
          texture => texture.status === "error"
        )) && (
        <div className="showcase-artwork-status" role="status">
          <span>
            {artworkError ||
              "Some assigned artwork is unavailable. Showing fallback surfaces."}
          </span>
          <button
            type="button"
            disabled={artworkLoading || editorBusy || editorOpen}
            onClick={() => {
              setFailedTextures([]);
              setArtworkReload(value => value + 1);
              frontTexture.retry();
              spineTexture.retry();
              backTexture.retry();
            }}
          >
            Retry artwork
          </button>
        </div>
      )}

      {error && (
        <p className="showcase-error" role="alert">{error}</p>
      )}
    </div>
  );
}