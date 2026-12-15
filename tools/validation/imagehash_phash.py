"""Reproduce ImageHash 4.3.2's default phash without installing it.

This validation-only helper follows imagehash.phash: grayscale, Pillow
LANCZOS resize to 32x32, scipy-style unnormalised DCT-II on both axes, the
8x8 low-frequency block and median threshold. It emits only 16-character
64-bit hexadecimal hashes; it never contacts a provider.
"""

from __future__ import annotations

import argparse
import json
from pathlib import Path

import numpy as np
from PIL import Image


def dct_type_ii(values: np.ndarray) -> np.ndarray:
    size = values.shape[0]
    indices = np.arange(size, dtype=np.float64)
    basis = np.cos(np.pi * (2 * indices[:, None] + 1) * indices[None, :] / (2 * size))
    return 2.0 * basis @ values


def phash(path: Path) -> str:
    resampling = getattr(Image, "Resampling", Image).LANCZOS
    with Image.open(path) as source:
        image = source.convert("L").resize((32, 32), resampling)
        pixels = np.asarray(image, dtype=np.float64)
    transformed = dct_type_ii(dct_type_ii(pixels).T).T
    low = transformed[:8, :8]
    threshold = float(np.median(low))
    bits = (low > threshold).reshape(-1)
    value = 0
    for bit in bits:
        value = (value << 1) | int(bool(bit))
    return f"{value:016x}"


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--directory", required=True)
    parser.add_argument("--pages", required=True, help="comma-separated one-based pages")
    parser.add_argument("--output", required=True)
    args = parser.parse_args()
    pages = [int(item) for item in args.pages.split(",") if item.strip()]
    directory = Path(args.directory)
    values = []
    for page in pages:
        path = directory / f"page-{page:04d}.jpg"
        if not path.is_file():
            raise SystemExit(f"missing extracted anchor: {path}")
        value = phash(path)
        if len(value) != 16 or any(character not in "0123456789abcdef" for character in value):
            raise SystemExit(f"invalid 64-bit hash for page {page}")
        values.append({"page": page, "coverHash": value})
    Path(args.output).write_text(json.dumps(values, indent=2) + "\n", encoding="utf-8")


if __name__ == "__main__":
    main()
