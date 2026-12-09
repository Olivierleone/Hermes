import type { ImgHTMLAttributes } from "react";
import { useArtworkUrl } from "../hooks/useArtworkRevision";

/** Properties for a reactive book cover image. */
type Props = Omit<
  ImgHTMLAttributes<HTMLImageElement>,
  "src"
> & {
  bookId: string;
  modified: number;
  size: number;
};

/** Refreshes displayed artwork when its manual override changes. */
export function ReactiveCoverImage({
  bookId,
  modified,
  size,
  ...props
}: Props) {
  const url = useArtworkUrl(bookId, modified, size);

  return <img {...props} src={url} />;
}
