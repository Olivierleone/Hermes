import {
  useEffect,
  useRef,
  useState,
  type CSSProperties,
} from "react";

import {
  getShowcaseArtwork,
  getShowcaseCandidates,
  artworkPreviewUrl,
  type ShowcaseCandidate,
  getBookMetadata,
  type MetadataResponse,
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

import { getGeneratedSpine } from "../lib/showcaseSpine";
import { getGeneratedBack } from "../lib/showcaseBack";
import { selectPresentationArtwork } from "../lib/showcaseSelection";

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

  const [spineMetadata, setSpineMetadata] =
    useState<MetadataResponse | null>(null);

  useEffect(() => {
    const controller = new AbortController();

    void getBookMetadata(book.id, controller.signal)
      .then(result => {
        if (!controller.signal.aborted &&
            result.bookId === book.id) {
          setSpineMetadata(result);
        }
      })
      .catch(() => {
        // Metadata is optional; keep the generated fallback.
      });

    return () => controller.abort();
  }, [book.id]);

  const generatedSpine = getGeneratedSpine(
    book.title,
    spineMetadata
  );

  const {
    summary: backSummary,
    creators: backCreators,
  } = getGeneratedBack(spineMetadata);

  const [automaticCandidates, setAutomaticCandidates] =
    useState<ShowcaseCandidate[]>([]);

  useEffect(() => {
    function dismissOutside(event: PointerEvent) {
      const menu = root.current?.querySelector<HTMLDetailsElement>(
        ".showcase-more[open]"
      );

      if (!menu) return;

      if (event.target instanceof Node &&
          !menu.contains(event.target)) {
        menu.open = false;
      }
    }

    function dismissEscape(event: KeyboardEvent) {
      if (event.key !== "Escape") return;

      const menu = root.current?.querySelector<HTMLDetailsElement>(
        ".showcase-more[open]"
      );

      if (!menu) return;

      menu.open = false;
      menu.querySelector("summary")?.focus();
    }

    document.addEventListener("pointerdown", dismissOutside, true);
    document.addEventListener("keydown", dismissEscape);

    return () => {
      document.removeEventListener("pointerdown", dismissOutside, true);
      document.removeEventListener("keydown", dismissEscape);
    };
  }, []);

  const [automaticScanning, setAutomaticScanning] =
    useState(false);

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

    if (item) return showcaseImageUrl(book.id, item);

    if (artworkLoading || artworkError) return "";

    const candidate = selectPresentationArtwork(
      automaticCandidates, surface, book.pageCount
    );

    return candidate ? artworkPreviewUrl(
      book.id,
      candidate.sourcePage,
      "archive",
      `${book.modified}-${book.size}-${candidate.sourcePage}`,
    ) : "";
  }

  useEffect(() => {
    if (artworkLoading || artworkError || editorOpen) {
      setAutomaticScanning(false);
      return;
    }

    const missing = ["front", "spine", "back"].some(
      surface => !artwork.some(item => item.surface === surface)
    );

    if (!missing) {
      setAutomaticCandidates([]);
      setAutomaticScanning(false);
      return;
    }

    const controller = new AbortController();

    setAutomaticScanning(true);

    void getShowcaseCandidates(
      book.id,
      controller.signal,
      !artwork.some(item => item.surface === "back")
    ).then(result => {
      if (controller.signal.aborted) return;

      if (
        result.sourceModified !== book.modified ||
        result.sourceSize !== book.size ||
        !Array.isArray(result.candidates)
      ) {
        setAutomaticCandidates([]);
        return;
      }

      setAutomaticCandidates(result.candidates);
    }).catch(() => {
      if (!controller.signal.aborted) {
        setAutomaticCandidates([]);
      }
    }).finally(() => {
      if (!controller.signal.aborted) {
        setAutomaticScanning(false);
      }
    });

    return () => controller.abort();
  }, [
    book.id,
    book.modified,
    book.size,
    artwork,
    artworkLoading,
    artworkError,
    editorOpen,
  ]);

  useEffect(() => {
    if (!root.current) return;

    root.current.dataset.automaticArtworkScanning =
      String(automaticScanning);

    root.current.dataset.automaticArtworkCandidates =
      String(automaticCandidates.length);
  }, [automaticScanning, automaticCandidates]);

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
      data-editor-open={editorOpen}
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

      <div className="showcase-workbench">
        <div className="showcase-model-panel">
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
                alt={`${book.title} front artwork`}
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
                alt={`${book.title} back artwork`}
                draggable={false}
                decoding="async"
                onError={() => rejectTexture(backTexture.url)}
              />
            ) : (
              <div
                className="showcase-generated-back"
                data-brand={generatedSpine.brand}
                aria-label={`Generated back cover for ${book.title}`}
              >
                <div className="showcase-back-heading">
                  {generatedSpine.publisher && (
                    <div className="showcase-back-publisher">
                      {generatedSpine.publisher}
                    </div>
                  )}

                  {generatedSpine.edition && (
                    <small className="showcase-back-edition">
                      {generatedSpine.edition}
                    </small>
                  )}

                  <strong className="showcase-back-title">
                    {generatedSpine.title}
                  </strong>

                  {generatedSpine.volume && (
                    <small>VOLUME {generatedSpine.volume}</small>
                  )}
                </div>

                {backSummary && (
                  <div className="showcase-back-synopsis">
                    <p>{backSummary}</p>
                  </div>
                )}

                <div className="showcase-back-footer">
                  {backCreators && (
                    <div className="showcase-back-credits">
                      {backCreators}
                    </div>
                  )}

                  {book.pageCount > 0 && (
                    <small>{book.pageCount} pages</small>
                  )}
                </div>
              </div>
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
                alt={`${book.title} spine artwork`}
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
              <div
                className="showcase-generated-spine"
                data-brand={generatedSpine.brand}
                data-wide={geometry.depth >= 32}
                aria-label={`Generated spine for ${book.title}`}
              >
                {geometry.depth >= 24 && (
                  <div className="showcase-spine-heading">
                    {generatedSpine.publisher && (
                      <div className="showcase-spine-publisher">
                        {generatedSpine.publisher}
                      </div>
                    )}
                    {generatedSpine.edition && (
                      <small className="showcase-spine-edition">
                        {generatedSpine.edition}
                      </small>
                    )}
                  </div>
                )}

                <span className="showcase-spine-title">
                  {generatedSpine.title}
                </span>

                {geometry.depth >= 24 && (
                  <div className="showcase-spine-footer">
                    {generatedSpine.creators && (
                      <small className="showcase-spine-creators">
                        {generatedSpine.creators}
                      </small>
                    )}
                    {generatedSpine.volume && (
                      <div className="showcase-spine-volume">
                        {generatedSpine.volume}
                      </div>
                    )}
                  </div>
                )}
              </div>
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

      <div className="showcase-compact-toolbar">
        <div className="showcase-presets">
          {[
            { label: "Front", x: 0, y: 0 },
            { label: "Spine", x: 0, y: 90 },
            { label: "Back", x: 0, y: 180 },
            { label: "Pages", x: 0, y: -90 },
          ].map(item => (
            <button
              key={item.label}
              type="button"
              aria-pressed={matchesShowcasePreset(
                view, item.x, item.y
              )}
              onClick={() => preset(item.x, item.y)}
            >
              {item.label}
            </button>
          ))}
        </div>

        <div className="showcase-controls">
          <button
            type="button"
            aria-label="Zoom out"
            title="Zoom out"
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
            title="Zoom in"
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

        <div className="showcase-utility-controls">
          <button
            type="button"
            onClick={() => void toggleFullscreen()}
          >
            {fullscreen ? "Exit fullscreen" : "Fullscreen"}
          </button>

          {museumMode ? (
            <>
              <button
                type="button"
                onClick={toggleMuseumMode}
              >
                Exit museum mode
              </button>

              <button
                type="button"
                aria-pressed={autoRotate}
                disabled={editorOpen || dragging}
                onClick={toggleAutoRotate}
              >
                {autoRotate ? "Pause rotation" : "Auto-rotate"}
              </button>
            </>
          ) : (
            <details className="showcase-more">
              <summary>More</summary>

              <div
                className="showcase-more-panel"
                onClick={event => {
                  if (
                    event.target instanceof Element &&
                    event.target.closest("button:not(:disabled)")
                  ) {
                    event.currentTarget.closest("details")
                      ?.removeAttribute("open");
                  }
                }}
              >
                <button
                  type="button"
                  onClick={() => preset(-8, -28)}
                >
                  Perspective
                </button>

                <button
                  type="button"
                  onClick={() => preset(-90, 0)}
                >
                  Top
                </button>

                <button
                  type="button"
                  onClick={() => preset(90, 0)}
                >
                  Bottom
                </button>

                <button
                  type="button"
                  onClick={() => rotate(0, -30)}
                >
                  Rotate left
                </button>

                <button
                  type="button"
                  onClick={() => rotate(0, 30)}
                >
                  Rotate right
                </button>

                <button
                  type="button"
                  onClick={() => rotate(-30, 0)}
                >
                  Tilt up
                </button>

                <button
                  type="button"
                  onClick={() => rotate(30, 0)}
                >
                  Tilt down
                </button>

                <button
                  type="button"
                  disabled={editorOpen || editorBusy}
                  onClick={toggleMuseumMode}
                >
                  Museum mode
                </button>

                <button
                  type="button"
                  aria-pressed={autoRotate}
                  disabled={editorOpen || dragging}
                  onClick={toggleAutoRotate}
                >
                  {autoRotate ? "Pause rotation" : "Auto-rotate"}
                </button>

                {isAdministrator() && !editorOpen && (
                  <button
                    type="button"
                    disabled={
                      editorBusy ||
                      artworkLoading ||
                      Boolean(artworkError)
                    }
                    onClick={event => {
                      setAutoRotate(false);
                      setEditorDirty(false);
                      setEditorOpen(true);
                      event.currentTarget.closest("details")
                        ?.removeAttribute("open");
                    }}
                  >
                    Edit showcase artwork
                  </button>
                )}
              </div>
            </details>
          )}

          {editorOpen && isAdministrator() && (
            <button
              type="button"
              disabled={editorBusy}
              onClick={() => {
                if (
                  editorDirty &&
                  !window.confirm(
                    "Close artwork editor? Unsaved crop adjustments will be discarded."
                  )
                ) return;

                setEditorDirty(false);
                setEditorOpen(false);
              }}
            >
              Close artwork editor
            </button>
          )}
        </div>
      </div>

        </div>
      {editorOpen && isAdministrator() && (
        <aside
          className="showcase-editor-panel"
          ref={element => {
            if (!element) return;

            let target = element.scrollTop;
            let frame = 0;

            const animate = () => {
              const remaining = target - element.scrollTop;

              if (Math.abs(remaining) < 1) {
                element.scrollTop = target;
                frame = 0;
                return;
              }

              element.scrollTop += remaining * 0.24;
              frame = requestAnimationFrame(animate);
            };

            const handleWheel = (event: WheelEvent) => {
              if (event.ctrlKey || event.defaultPrevented) return;

              const maximum = Math.max(
                0,
                element.scrollHeight - element.clientHeight
              );

              if (maximum === 0) return;

              event.preventDefault();
              event.stopPropagation();

              const multiplier =
                event.deltaMode === 1 ? 16 :
                event.deltaMode === 2 ? element.clientHeight : 1;

              if (!frame) target = element.scrollTop;

              target = Math.max(
                0,
                Math.min(maximum, target + event.deltaY * multiplier)
              );

              if (!frame) {
                frame = requestAnimationFrame(animate);
              }
            };

            element.addEventListener("wheel", handleWheel, {
              passive: false
            });

            return () => {
              element.removeEventListener("wheel", handleWheel);
              if (frame) cancelAnimationFrame(frame);
            };
          }}
        >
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
        </aside>
      )}
      </div>

      <footer className="showcase-footer">
        <span>
          Drag to rotate. Pinch or scroll while focused to zoom.
        </span>

        <div className="showcase-artwork-indicators">
          <span data-assigned={authenticFront}>
            <strong>Front</strong>
            {authenticFront
              ? (artwork.some(a => a.surface === "front") ? "Assigned artwork" : "Detected artwork")
              : cover.state === "image"
                ? "Library cover"
                : "Unavailable"}
          </span>

          <span data-assigned={authenticSpine}>
            <strong>Spine</strong>
            {authenticSpine ? (artwork.some(a => a.surface === "spine") ? "Assigned artwork" : "Detected artwork") : "Generated"}
          </span>

          <span data-assigned={authenticBack}>
            <strong>Back</strong>
            {authenticBack
              ? (artwork.some(a => a.surface === "back")
                  ? "Assigned artwork"
                  : "Detected artwork")
              : automaticScanning &&
                !artwork.some(a => a.surface === "back")
                ? "Detecting artwork..."
                : "Generated"}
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
