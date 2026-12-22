import { useEffect, useId, useRef, useState } from "react";
import { authFetch, sessionEpoch } from "../lib/authSession";
import { useCover } from "../hooks/useCover";
import { getBook, type Book } from "../lib/api";
import { DirectoryPortrait } from "./CharacterDirectory";

interface ProfileCharacter {
  id: number;
  name: string;
  provider: string;
  externalId: string;
  portraitBookId: string;
  hasPortrait: boolean;
}

interface ProfileBook {
  id: string;
  title: string;
  modified: string;
  size: number;
}

interface BookPage {
  books: ProfileBook[];
  hasMore: boolean;
  nextCursor: string;
}

function ProfileBookCard({
  book,
  disabled,
  opening,
  onOpen,
}: {
  book: ProfileBook;
  disabled: boolean;
  opening: boolean;
  onOpen: () => void;
}) {
  const cover = useCover(
    book.id,
    book.modified,
    book.size,
    true,
  );

  return (
    <button
      type="button"
      className="atlas-profile-book"
      disabled={disabled}
      onClick={onOpen}
      aria-label={`Read ${book.title}`}
    >
      <div
        className="atlas-comic-preview-art"
        ref={cover.containerRef}
      >
        {cover.state === "image" ? (
          <img
            src={cover.url}
            alt=""
            decoding="async"
            loading="lazy"
            onError={cover.onImageError}
          />
        ) : (
          <div className="atlas-comic-preview-placeholder">
            <small>Cover unavailable</small>
          </div>
        )}
      </div>
      <strong>{book.title}</strong>
          <span className="atlas-profile-read-label">
        {opening ? "Opening..." : "Read comic"}
      </span>
    </button>
  );
}

export default function RealityCharacterProfile({
  character,
  onClose,
  onOpenBook,
}: {
  character: ProfileCharacter;
  onClose: () => void;
  onOpenBook: (book: Book) => void;
}) {
  const dialog = useRef<HTMLDialogElement>(null);
  const titleId = useId();
  const openRequest = useRef<AbortController | null>(null);
  const [openingBook, setOpeningBook] = useState("");
  const [openError, setOpenError] = useState("");

  useEffect(() => {
    return () => {
      openRequest.current?.abort();
      openRequest.current = null;
    };
  }, []);

  function closeProfile() {
    openRequest.current?.abort();
    openRequest.current = null;
    onClose();
  }

  async function openComic(book: ProfileBook) {
    if (openRequest.current) return;

    const controller = new AbortController();
    const generation = sessionEpoch();

    openRequest.current = controller;
    setOpeningBook(book.id);
    setOpenError("");

    const current = () =>
      !controller.signal.aborted &&
      generation === sessionEpoch() &&
      openRequest.current === controller;

    try {
      const archive = await getBook(
        book.id,
        controller.signal,
      );

      if (!current()) return;

      if (archive.id !== book.id) {
        throw new Error("Comic identity changed");
      }

      onOpenBook(archive);
      closeProfile();
    } catch {
      if (current()) {
        setOpenError("Unable to open this comic. Please try again.");
      }
    } finally {
      if (openRequest.current === controller) {
        openRequest.current = null;

        if (
          !controller.signal.aborted &&
          generation === sessionEpoch()
        ) {
          setOpeningBook("");
        }
      }
    }
  }

  const [books, setBooks] = useState<ProfileBook[]>([]);
  const [cursor, setCursor] = useState("");
  const [nextCursor, setNextCursor] = useState("");
  const [revision, setRevision] = useState(0);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState("");

  useEffect(() => {
    const element = dialog.current;
    if (!element) return;

    element.showModal();

    return () => {
      if (element.open) element.close();
    };
  }, []);

  useEffect(() => {
    const controller = new AbortController();
    const generation = sessionEpoch();

    const current = () =>
      !controller.signal.aborted &&
      generation === sessionEpoch();

    setLoading(true);
    setError("");

    async function load() {
      try {
        const response = await authFetch(
          `/api/characters/${character.id}/books?after=` +
          encodeURIComponent(cursor),
          {
            signal: controller.signal,
            cache: "no-store",
          }
        );

        if (!response.ok) {
          throw new Error("Appearances unavailable");
        }

        const data: BookPage = await response.json();

        if (!current()) return;

        if (
          !data ||
          !Array.isArray(data.books) ||
          data.books.length > 48 ||
          typeof data.hasMore !== "boolean" ||
          typeof data.nextCursor !== "string" ||
          (
            data.hasMore &&
            (
              !data.nextCursor ||
              data.nextCursor === cursor ||
              data.books.length === 0
            )
          )
        ) {
          throw new Error("Invalid appearance page");
        }

        const seen = new Set<string>();

        for (const book of data.books) {
          if (
            !book ||
            typeof book.id !== "string" ||
            !book.id ||
            seen.has(book.id) ||
            typeof book.title !== "string" ||
            typeof book.modified !== "string" ||
            !Number.isSafeInteger(book.size) ||
            book.size < 0
          ) {
            throw new Error("Invalid comic identity");
          }

          seen.add(book.id);
        }

        setBooks(previous =>
          cursor === ""
            ? data.books
            : [
                ...previous,
                ...data.books.filter(book =>
                  !previous.some(item => item.id === book.id)
                ),
              ]
        );

        setNextCursor(data.hasMore ? data.nextCursor : "");
      } catch {
        if (current()) {
          setError("Unable to load associated comics.");
        }
      } finally {
        if (current()) setLoading(false);
      }
    }

    void load();

    return () => controller.abort();
  }, [character.id, cursor, revision]);

  return (
    <dialog
      ref={dialog}
      className="atlas-character-profile-dialog"
      aria-labelledby={titleId}
      onCancel={event => {
        event.preventDefault();
        closeProfile();
      }}
    >
      <header className="atlas-profile-header">
        <span>CHARACTER ENCYCLOPEDIA</span>
        <button
          type="button"
          className="hermes-character-action"
          onClick={closeProfile}
          autoFocus
        >
          Close profile
        </button>
      </header>

      <div className="atlas-profile-hero">
        <div className="atlas-profile-portrait">
          <DirectoryPortrait character={character} />
        </div>

        <div className="atlas-profile-identity">
          <small>Documented character identity</small>
          <h2 id={titleId}>{character.name}</h2>

          <p>Metadata source: {character.provider}</p>

          <p>
            This character appears in an indexed comic
            associated with the selected reality.
          </p>

          <p className="atlas-character-evidence">
            Generic reference portrait. Reality-specific
            incarnations and individual page appearances
            are not verified.
          </p>

          <p className="atlas-character-evidence">
            A sourced biography is not available yet.
          </p>
        </div>
      </div>

      <section className="atlas-profile-appearances">
        <h3>Associated comics in your collection</h3>

        <p className="atlas-character-evidence">
          These are indexed comic appearances across your
          accessible collection, not exclusively this reality.
          Collected editions display their archive covers.
        </p>

        {openError && <p role="alert">{openError}</p>}

        <div className="atlas-profile-book-grid">
          {books.map(book => (
            <ProfileBookCard
              key={book.id}
              book={book}
              disabled={Boolean(openingBook)}
              opening={openingBook === book.id}
              onOpen={() => void openComic(book)}
            />
          ))}
        </div>

        {loading && (
          <p role="status">Loading comic appearances...</p>
        )}

        {error && (
          <div role="alert">
            <p>{error}</p>
            <button
              type="button"
              onClick={() => setRevision(value => value + 1)}
            >
              Retry
            </button>
          </div>
        )}

        {!loading && !error && books.length === 0 && (
          <p>No accessible comic appearances found.</p>
        )}

        {nextCursor && !loading && !error && (
          <button
            type="button"
            className="hermes-character-action"
            onClick={() => setCursor(nextCursor)}
          >
            Load more comics
          </button>
        )}
      </section>
    </dialog>
  );
}
