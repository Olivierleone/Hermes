import { useEffect, useRef, useState } from "react";
import { authFetch, sessionEpoch } from "../lib/authSession";
import { getBook, type Book } from "../lib/api";
import {
  portraitRequestLimiter,
  PORTRAIT_REQUEST_TIMEOUT,
} from "../lib/portraitRequestLimiter";
import "./book-characters.css";

interface DirectoryCharacter {
  id: number;
  name: string;
  provider: string;
  externalId: string;
  portraitBookId: string;
  hasPortrait: boolean;
}

interface CharacterBook {
  id: string;
  title: string;
  modified: string;
  size: number;
}

interface CharacterPage {
  characters: DirectoryCharacter[];
  hasMore: boolean;
  nextCursor: number;
}

interface BookPage {
  books: CharacterBook[];
  hasMore: boolean;
  nextCursor: string;
}

export function DirectoryPortrait({
    character,
}: {
    character: DirectoryCharacter;
}) {
    const identity = JSON.stringify([
        sessionEpoch(),
        character.id,
        character.provider,
        character.externalId,
        character.portraitBookId,
        character.hasPortrait,
    ]);

    return (
        <DirectoryPortraitImage
            key={identity}
            character={character}
        />
    );
}

function DirectoryPortraitImage({
  character,
}: {
  character: DirectoryCharacter;
}) {
  const [url, setUrl] = useState("");
  const [visible, setVisible] = useState(false);
  const container = useRef<HTMLDivElement>(null);

  useEffect(() => {
    const element = container.current;

    if (!element) return;

    if (!("IntersectionObserver" in window)) {
      setVisible(true);
      return;
    }

    const observer = new IntersectionObserver(
      entries => {
        if (entries.some(entry => entry.isIntersecting)) {
          setVisible(true);
          observer.disconnect();
        }
      },
      { rootMargin: "150px" }
    );

    observer.observe(element);

    return () => observer.disconnect();
  }, []);

  useEffect(() => {
    setUrl("");

    if (
      !visible ||
      !character.hasPortrait ||
      !character.portraitBookId ||
      !Number.isSafeInteger(character.id) ||
      character.id < 1
    ) return;

    const controller = new AbortController();
    const generation = sessionEpoch();

    let objectUrl = "";

    async function load() {
      try {
        await portraitRequestLimiter.run(async () => {
          if (
            controller.signal.aborted ||
            generation !== sessionEpoch()
          ) return;

          const timeout = setTimeout(
            () => controller.abort(),
            PORTRAIT_REQUEST_TIMEOUT
          );

          try {
            const response = await authFetch(
              `/api/books/${encodeURIComponent(character.portraitBookId)}` +
              `/characters/${character.id}/portrait`,
              {
                signal: controller.signal,
                cache: "no-store",
              }
            );

            if (!response.ok) return;

            if (
              !response.headers
                .get("content-type")
                ?.startsWith("image/jpeg")
            ) return;

            const blob = await response.blob();

            if (
              controller.signal.aborted ||
              generation !== sessionEpoch() ||
              blob.size === 0 ||
              blob.size > 10 * 1024 * 1024
            ) return;

            objectUrl = URL.createObjectURL(blob);
            setUrl(objectUrl);
          } finally {
            clearTimeout(timeout);
          }
        }, controller.signal);
      } catch {
        // Unavailable artwork uses a placeholder.
      }
    }

    void load();

    return () => {
      controller.abort();

      if (objectUrl) {
        URL.revokeObjectURL(objectUrl);
      }
    };
  }, [
    visible,
    character.id,
    character.portraitBookId,
    character.hasPortrait,
  ]);

  return (
    <div
      ref={container}
      className="hermes-directory-portrait"
    >
      {url ? (
        <img
          src={url}
          className="hermes-character-portrait"
          alt={character.name}
          decoding="async"
          onError={() => setUrl("")}
        />
      ) : (
        <div
          className="hermes-character-placeholder"
          aria-label="Portrait unavailable"
        >
          <svg
            viewBox="0 0 48 48"
            width="48"
            height="48"
            fill="none"
            stroke="currentColor"
            strokeWidth="1.5"
            aria-hidden="true"
          >
            <circle cx="24" cy="16" r="8"/>
            <path d="M8 42v-4c0-9 7-14 16-14s16 5 16 14v4"/>
          </svg>
        </div>
      )}
    </div>
  );
}

export default function CharacterDirectory({
  onOpen,
}: {
  onOpen: (book: Book) => void;
}) {
  const [query, setQuery] = useState("");
  const [search, setSearch] = useState("");
  const [cursor, setCursor] = useState(0);
  const [nextCursor, setNextCursor] = useState(0);

  const [characters, setCharacters] =
    useState<DirectoryCharacter[]>([]);

  const [selected, setSelected] =
    useState<DirectoryCharacter | null>(null);

  const [books, setBooks] =
    useState<CharacterBook[]>([]);

  const [bookCursor, setBookCursor] = useState("");
  const [nextBookCursor, setNextBookCursor] =
    useState("");

  const [loading, setLoading] = useState(true);
  const [booksLoading, setBooksLoading] = useState(false);
  const [opening, setOpening] = useState(false);

  const [error, setError] = useState("");
  const [bookError, setBookError] = useState("");
  const [revision, setRevision] = useState(0);

  const openRequest =
    useRef<AbortController | null>(null);

  useEffect(() => {
    const timer = window.setTimeout(() => {
      setCursor(0);
      setSearch(query.trim());
    }, 300);

    return () => window.clearTimeout(timer);
  }, [query]);

  useEffect(() => {
    const controller = new AbortController();
    const generation = sessionEpoch();

    setLoading(true);
    setError("");

    async function load() {
      try {
        const params = new URLSearchParams({
          q: search,
          after: String(cursor),
        });

        const response = await authFetch(
          `/api/characters?${params}`,
          {
            signal: controller.signal,
            cache: "no-store",
          }
        );

        if (!response.ok) {
          throw new Error("Unable to load characters.");
        }

        const data: CharacterPage =
          await response.json();

        if (!Array.isArray(data.characters)) {
          throw new Error("Invalid character response.");
        }

        if (
          controller.signal.aborted ||
          generation !== sessionEpoch()
        ) return;

        setCharacters(previous =>
          cursor === 0
            ? data.characters
            : [
                ...previous,
                ...data.characters.filter(item =>
                  !previous.some(
                    existing => existing.id === item.id
                  )
                ),
              ]
        );

        setNextCursor(
          data.hasMore ? data.nextCursor : 0
        );
      } catch {
        if (!controller.signal.aborted) {
          setError("Unable to load characters.");
        }
      } finally {
        if (!controller.signal.aborted) {
          setLoading(false);
        }
      }
    }

    void load();

    return () => controller.abort();
  }, [search, cursor, revision]);

  useEffect(() => {
    if (!selected) return;

    const controller = new AbortController();
    const generation = sessionEpoch();

    setBooksLoading(true);
    setBookError("");

    async function load() {
      try {
        const response = await authFetch(
          `/api/characters/${selected!.id}/books?after=` +
          encodeURIComponent(bookCursor),
          {
            signal: controller.signal,
            cache: "no-store",
          }
        );

        if (!response.ok) {
          throw new Error("Unable to load appearances.");
        }

        const data: BookPage =
          await response.json();

        if (!Array.isArray(data.books)) {
          throw new Error("Invalid appearances.");
        }

        if (
          controller.signal.aborted ||
          generation !== sessionEpoch()
        ) return;

        setBooks(previous =>
          bookCursor === ""
            ? data.books
            : [
                ...previous,
                ...data.books.filter(item =>
                  !previous.some(
                    existing => existing.id === item.id
                  )
                ),
              ]
        );

        setNextBookCursor(
          data.hasMore ? data.nextCursor : ""
        );
      } catch {
        if (!controller.signal.aborted) {
          setBookError("Unable to load associated comics.");
        }
      } finally {
        if (!controller.signal.aborted) {
          setBooksLoading(false);
        }
      }
    }

    void load();

    return () => controller.abort();
  }, [selected, bookCursor, revision]);

  useEffect(() => {
    return () => openRequest.current?.abort();
  }, []);

  function selectCharacter(
    character: DirectoryCharacter
  ) {
    openRequest.current?.abort();
    openRequest.current = null;

    setOpening(false);
    setBooks([]);
    setBookCursor("");
    setNextBookCursor("");
    setBookError("");
    setSelected(character);
  }

  function closeProfile() {
    openRequest.current?.abort();
    openRequest.current = null;

    setOpening(false);
    setSelected(null);
    setBooks([]);
  }

  async function openBook(book: CharacterBook) {
    if (openRequest.current) return;

    const controller = new AbortController();
    const generation = sessionEpoch();

    openRequest.current = controller;

    setOpening(true);
    setBookError("");

    try {
      const current = await getBook(
        book.id,
        controller.signal
      );

      if (
        !controller.signal.aborted &&
        generation === sessionEpoch()
      ) {
        onOpen(current);
      }
    } catch {
      if (!controller.signal.aborted) {
        setBookError("Unable to open this comic.");
      }
    } finally {
      if (openRequest.current === controller) {
        openRequest.current = null;
        setOpening(false);
      }
    }
  }

  return (
    <section className="hermes-character-directory">
      <header className="hermes-directory-header">
        <div>
          <span className="cosmic-kicker">
            CHARACTER ARCHIVE
          </span>

          <h1>Characters</h1>

          <p>
            Discover characters across your indexed comics.
          </p>
        </div>

        <button
          type="button"
          className="hermes-character-action"
          disabled={loading}
          onClick={() => {
            setCursor(0);
            setRevision(value => value + 1);
          }}
        >
          Refresh
        </button>
      </header>

      {selected ? (
        <>
          <button
            type="button"
            className="hermes-character-action"
            onClick={closeProfile}
          >
            &larr; Back to characters
          </button>

          <article className="hermes-character-profile">
            <div className="hermes-character-profile-art">
              <DirectoryPortrait
                key={selected.id}
                character={selected}
              />
            </div>

            <div className="hermes-character-profile-info">
              <span className="hermes-character-eyebrow">
                Character identity
              </span>

              <h3>{selected.name}</h3>

              <p>Source: {selected.provider}</p>

              <p className="hermes-character-provenance">
                Generic reference artwork.
                Universe variants and page appearances
                are not verified.
              </p>
            </div>
          </article>

          <div className="hermes-character-heading">
            <div>
              <h2>Associated comics</h2>
              <p>{books.length} loaded</p>
            </div>
          </div>

          {bookError && (
            <p role="alert">{bookError}</p>
          )}

          <div className="hermes-directory-books">
            {books.map(book => (
              <article
                key={book.id}
                className="hermes-directory-book"
              >
                <strong>{book.title}</strong>

                <button
                  type="button"
                  className="hermes-character-action"
                  disabled={opening}
                  onClick={() => void openBook(book)}
                >
                  Read comic
                </button>
              </article>
            ))}
          </div>

          {booksLoading && (
            <p role="status">Loading associated comics...</p>
          )}

          {!booksLoading &&
            !bookError &&
            books.length === 0 && (
              <p>No accessible comic appearances found.</p>
            )}

          {nextBookCursor && !booksLoading && (
            <button
              type="button"
              className="hermes-character-action"
              onClick={() =>
                setBookCursor(nextBookCursor)
              }
            >
              Load more comics
            </button>
          )}
        </>
      ) : (
        <>
          <div className="hermes-character-heading">
            <input
              type="search"
              value={query}
              maxLength={200}
              placeholder="Search characters..."
              aria-label="Search character directory"
              onChange={event =>
                setQuery(event.target.value)
              }
            />

            <p>{characters.length} characters loaded</p>
          </div>

          {error && (
            <div
              className="hermes-character-empty"
              role="alert"
            >
              <p>{error}</p>
              <button
                type="button"
                className="hermes-character-action"
                onClick={() =>
                  setRevision(value => value + 1)
                }
              >
                Retry
              </button>
            </div>
          )}

          <div className="hermes-character-grid">
            {characters.map(character => (
              <button
                type="button"
                className="hermes-character-card"
                key={character.id}
                onClick={() =>
                  selectCharacter(character)
                }
              >
                <div className="hermes-character-art">
                  <DirectoryPortrait
                    character={character}
                  />
                </div>

                <div className="hermes-character-card-info">
                  <strong>{character.name}</strong>
                  <span>View character</span>
                </div>
              </button>
            ))}
          </div>

          {loading && (
            <p role="status">Loading characters...</p>
          )}

          {!loading &&
            !error &&
            characters.length === 0 && (
              <div className="hermes-character-empty">
                {search
                  ? "No matching characters."
                  : "No indexed characters available yet."}
              </div>
            )}

          {!loading && nextCursor > 0 && (
            <button
              type="button"
              className="hermes-character-action"
              onClick={() => setCursor(nextCursor)}
            >
              Load more characters
            </button>
          )}
        </>
      )}
    </section>
  );
}
