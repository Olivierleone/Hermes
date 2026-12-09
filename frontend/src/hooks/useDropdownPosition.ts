import {
  useLayoutEffect,
  useRef,
  useState,
} from "react";

import type { CSSProperties } from "react";

/**
 * Positions a dropdown within the visible viewport.
 * Automatically flips above its trigger when needed.
 * Updates when scrolling, resizing or menu content changes.
 */
export function useDropdownPosition(open: boolean) {
  const triggerRef = useRef<HTMLButtonElement>(null);
  const dropdownRef = useRef<HTMLDivElement>(null);

  const [style, setStyle] = useState<CSSProperties>({
    visibility: "hidden",
  });

  useLayoutEffect(() => {
    if (!open) return;

    const trigger = triggerRef.current;
    const dropdown = dropdownRef.current;

    if (!trigger || !dropdown) return;

    const margin = 12;
    const gap = 6;

    /** Recalculates the available menu placement. */
    function update() {
      if (!trigger || !dropdown) return;

      const anchor = trigger.getBoundingClientRect();
      const viewportWidth = document.documentElement.clientWidth;
      const viewportHeight = document.documentElement.clientHeight;

      const width = Math.min(
        dropdown.offsetWidth,
        viewportWidth - margin * 2
      );

      const height = dropdown.scrollHeight + 2;

      const below =
        viewportHeight - anchor.bottom - gap - margin;

      const above = anchor.top - gap - margin;

      const flip = height > below && above > below;

      const maxHeight = Math.max(
        0,
        flip ? above : below
      );

      const visibleHeight = Math.min(height, maxHeight);

      const left = Math.max(
        margin,
        Math.min(
          anchor.right - width,
          viewportWidth - width - margin
        )
      );

      const top = flip
        ? anchor.top - gap - visibleHeight
        : anchor.bottom + gap;

      setStyle({
        position: "fixed",
        left,
        top,
        right: "auto",
        bottom: "auto",
        maxWidth: viewportWidth - margin * 2,
        maxHeight,
        visibility: "visible",
        overflowY: "auto",
      });
    }

    update();

    window.addEventListener("resize", update);
    window.addEventListener("scroll", update, true);

    const observer = new ResizeObserver(update);
    observer.observe(dropdown);

    return () => {
      window.removeEventListener("resize", update);
      window.removeEventListener("scroll", update, true);
      observer.disconnect();
    };
  }, [open]);

  return {
    triggerRef,
    dropdownRef,
    style,
  };
}
