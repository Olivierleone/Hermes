const paths = {
  home: "M3 10 12 3l9 7v11h-6v-7H9v7H3z",
  books: "M4 4h4v16H4z M10 4h4v16h-4z M16 5l3-1 5 15-4 1z",
  series: "m12 3 9 5-9 5-9-5z M3 12l9 5 9-5 M3 16l9 5 9-5",
  collections: "M7 3h13v16H7z M4 6H3v16h14v-1 M10 7h7 M10 11h7",
  heart: "M20.8 5.6a5.5 5.5 0 0 0-7.8 0l-1 1-1-1a5.5 5.5 0 0 0-7.8 7.8L12 22l8.8-8.6a5.5 5.5 0 0 0 0-7.8z",
  reading: "M12 6v15 M3 4c4-1 7 0 9 2 2-2 5-3 9-2v15c-4-1-7 0-9 2-2-2-5-3-9-2z",
  universe: "M12 2a10 10 0 1 0 0 20 10 10 0 1 0 0-20 M2 12h20 M12 2c-6 6-6 14 0 20 M12 2c6 6 6 14 0 20",
  folder: "M3 5h7l2 3h9v12H3z",
  chevron: "m9 6 6 6-6 6",
  settings: "M9 3h6l1 3 3 1 2 5-2 5-3 1-1 3H9l-1-3-3-1-2-5 2-5 3-1z M12 9a3 3 0 1 0 0 6 3 3 0 1 0 0-6",
  account: "M12 3a4 4 0 1 0 0 8 4 4 0 1 0 0-8 M4 21v-2a8 8 0 0 1 16 0v2",
  logout: "M10 3H4v18h6 M9 12h12 M17 8l4 4-4 4",
} as const;

export default function SidebarIcon({
  name,
}: {
  name: keyof typeof paths;
}) {
  return (
    <svg
      className="sidebar-icon"
      viewBox="0 0 24 24"
      width="18"
      height="18"
      fill="none"
      stroke="currentColor"
      strokeWidth="1.65"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
      focusable="false"
    >
      <path d={paths[name]} />
    </svg>
  );
}
