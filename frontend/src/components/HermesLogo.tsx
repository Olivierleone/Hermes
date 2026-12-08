import React from "react";

/**
 * Properties controlling the Hermes brand layout.
 */
type Props = {
  compact?: boolean;
};

/**
 * Renders the Hermes lightning symbol and wordmark.
 *
 * The SVG inherits its color from CSS, allowing the logo
 * to adapt to every application theme without external assets.
 *
 * @param props - Optional compact horizontal layout.
 */
export default function HermesLogo({
  compact = false,
}: Props) {
  return (
    <span
      className={
        compact
          ? "hermes-logo hermes-logo-compact"
          : "hermes-logo"
      }
      aria-hidden="true"
    >
      <svg
        className="hermes-logo-mark"
        viewBox="0 0 48 48"
        fill="currentColor"
        focusable="false"
      >
        <path d="M27 2 L7 27 H22 L17 46 L42 19 H27 L34 2 Z" />
      </svg>

      <span className="hermes-logo-wordmark">
        HERMES
      </span>
    </span>
  );
}
