import "../franchise-artwork.css";

/** Locally rendered visual identity for a known franchise. */
type FranchiseIdentity = {
  title: string;
  subtitle: string;
  accent: string;
};

/** Recognizable franchise identities without external artwork. */
const IDENTITIES: Record<string, FranchiseIdentity> = {
  marvel: {
    title: "MARVEL",
    subtitle: "THE MARVEL UNIVERSE",
    accent: "#ed4665",
  },
  dc: {
    title: "DC",
    subtitle: "THE DC MULTIVERSE",
    accent: "#528dff",
  },
  "gi-joe": {
    title: "G.I. JOE",
    subtitle: "A REAL AMERICAN HERO",
    accent: "#8baa79",
  },
  "star-trek": {
    title: "STAR TREK",
    subtitle: "THE FINAL FRONTIER",
    accent: "#67c8ee",
  },
  "star-wars": {
    title: "STAR WARS",
    subtitle: "A GALAXY FAR, FAR AWAY",
    accent: "#e1ba65",
  },
  transformers: {
    title: "TRANSFORMERS",
    subtitle: "MORE THAN MEETS THE EYE",
    accent: "#9387ff",
  },
  godzilla: {
    title: "GODZILLA",
    subtitle: "KING OF THE MONSTERS",
    accent: "#66bfa0",
  },
  tmnt: {
    title: "TMNT",
    subtitle: "TEENAGE MUTANT NINJA TURTLES",
    accent: "#7fc961",
  },
  hellboy: {
    title: "HELLBOY",
    subtitle: "THE HELLBOY UNIVERSE",
    accent: "#d65c49",
  },
  alien: {
    title: "ALIEN",
    subtitle: "THE ALIEN UNIVERSE",
    accent: "#84b89a",
  },
  predator: {
    title: "PREDATOR",
    subtitle: "THE PREDATOR UNIVERSE",
    accent: "#d2a463",
  },
  sonic: {
    title: "SONIC",
    subtitle: "THE SONIC UNIVERSE",
    accent: "#5299ff",
  },
  spawn: {
    title: "SPAWN",
    subtitle: "THE SPAWN UNIVERSE",
    accent: "#96c970",
  },
  invincible: {
    title: "INVINCIBLE",
    subtitle: "THE INVINCIBLE UNIVERSE",
    accent: "#efd450",
  },
  "walking-dead": {
    title: "THE WALKING DEAD",
    subtitle: "THE WALKING DEAD UNIVERSE",
    accent: "#b4b5a5",
  },
  "doctor-who": {
    title: "DOCTOR WHO",
    subtitle: "TIME AND SPACE",
    accent: "#6795ec",
  },
  "power-rangers": {
    title: "POWER RANGERS",
    subtitle: "THE MORPHIN GRID",
    accent: "#e4778c",
  },
};

/** Indicates whether a franchise has a dedicated local identity. */
export function hasFranchiseArtwork(id: string): boolean {
  return Object.prototype.hasOwnProperty.call(IDENTITIES, id);
}

/** Displays franchise-specific typography in a cosmic environment. */
export default function FranchiseArtwork({ id }: { id: string }) {
  if (!hasFranchiseArtwork(id)) return null;

  const identity = IDENTITIES[id];

  return (
    <div
      className={`franchise-artwork franchise-artwork--${id}`}
      style={{ color: identity.accent }}
      aria-hidden="true"
    >
      <div className="franchise-artwork-stars" />
      <div className="franchise-artwork-orbit" />
      <div className="franchise-artwork-planet" />
      <div className="franchise-artwork-content">
        <span className="franchise-artwork-title">
          {identity.title}
        </span>
        <span className="franchise-artwork-subtitle">
          {identity.subtitle}
        </span>
      </div>
    </div>
  );
}