import { useEffect, useState } from "react";

import { sessionEpoch } from "../lib/authSession";

import {
  loadShowcaseImage,
  SHOWCASE_TEXTURE_LIMIT,
} from "../lib/showcaseImageLoader";

type ImageState = {
  path: string;
  generation: number;
  url: string;
  status: "idle" | "loading" | "ready" | "error";
  error: string;
};

export function useShowcaseImage(
  path: string,
  maxBytes = SHOWCASE_TEXTURE_LIMIT
) {
  const generation = sessionEpoch();

  const [state, setState] = useState<ImageState>({
    path: "",
    generation,
    url: "",
    status: "idle",
    error: "",
  });

  const [retry, setRetry] = useState(0);

  useEffect(() => {
    const controller = new AbortController();
    let objectUrl = "";

    const initial: ImageState = {
      path,
      generation,
      url: "",
      status: path ? "loading" : "idle",
      error: "",
    };

    setState(initial);

    if (path) {
      void loadShowcaseImage(
        path, controller.signal, maxBytes
      ).then(blob => {
        if (
          controller.signal.aborted ||
          generation !== sessionEpoch()
        ) return;

        objectUrl = URL.createObjectURL(blob);

        setState({
          ...initial,
          url: objectUrl,
          status: "ready",
        });
      }).catch(error => {
        if (
          controller.signal.aborted ||
          generation !== sessionEpoch()
        ) return;

        setState({
          ...initial,
          status: "error",
          error: error instanceof Error
            ? error.message
            : "Unable to load artwork.",
        });
      });
    }

    return () => {
      controller.abort();

      if (objectUrl) {
        URL.revokeObjectURL(objectUrl);
      }
    };
  }, [path, generation, maxBytes, retry]);

  const current: ImageState =
    state.path === path && state.generation === generation
      ? state
      : {
          path,
          generation,
          url: "",
          status: path ? "loading" : "idle",
          error: "",
        };

  return {
    ...current,
    retry: () => setRetry(value => value + 1),
  };
}