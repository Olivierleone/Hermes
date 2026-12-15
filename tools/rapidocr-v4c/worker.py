"""Optional persistent RapidOCR worker for Hermes validation.

The process loads RapidOCR V4 once, then exchanges bounded JPEG/JSON frames:
4-byte big-endian payload length + JPEG bytes in, followed by the same framing
around one bounded JSON response. Stdout is reserved for frames; diagnostics go
to stderr. Hermes remains fully functional when this process is absent.
"""

from __future__ import annotations

import contextlib
import json
import os
import struct
import sys
from statistics import fmean

from typing import TYPE_CHECKING

if TYPE_CHECKING:
    from rapidocr_onnxruntime import RapidOCR

MAX_PAYLOAD = 2 << 20
MAX_OUTPUT = 64 << 10
MAX_TEXT = 512
MAX_BOXES = 64


def bounded_int(name: str, default: int, minimum: int, maximum: int) -> int:
    try:
        value = int(os.environ.get(name, default))
    except (TypeError, ValueError):
        value = default
    return max(minimum, min(maximum, value))


def available_cpus() -> int:
    try:
        return max(1, len(os.sched_getaffinity(0)))
    except (AttributeError, OSError):
        return max(1, os.cpu_count() or 1)


def default_ocr_threads() -> int:
    cpus = available_cpus()
    if cpus <= 2:
        return 1
    if cpus <= 8:
        return 2
    return 4


def read_frame() -> bytes | None:
    header = sys.stdin.buffer.read(4)
    if not header:
        return None
    if len(header) != 4:
        raise RuntimeError("truncated request header")
    length = struct.unpack(">I", header)[0]
    if length == 0 or length > MAX_PAYLOAD:
        raise RuntimeError("request payload limit exceeded")
    payload = sys.stdin.buffer.read(length)
    if len(payload) != length:
        raise RuntimeError("truncated request payload")
    return payload


def write_frame(value: dict) -> None:
    encoded = json.dumps(value, ensure_ascii=False, separators=(",", ":")).encode("utf-8")
    if len(encoded) > MAX_OUTPUT:
        encoded = json.dumps(
            {"backend": "rapidocr-onnxruntime-1.4.4", "text": "", "confidence": 0.0, "boxes": []},
            separators=(",", ":"),
        ).encode("utf-8")
    sys.stdout.buffer.write(struct.pack(">I", len(encoded)))
    sys.stdout.buffer.write(encoded)
    sys.stdout.buffer.flush()


def recognize(engine: RapidOCR, payload: bytes) -> dict:
    result, _timing = engine(payload)
    boxes = []
    texts = []
    confidences = []
    for item in result or []:
        if len(item) < 3:
            continue
        polygon, text, confidence = item[0], str(item[1]), float(item[2])
        points = [(float(point[0]), float(point[1])) for point in polygon]
        if not points:
            continue
        left = int(min(point[0] for point in points))
        top = int(min(point[1] for point in points))
        right = int(max(point[0] for point in points))
        bottom = int(max(point[1] for point in points))
        boxes.append({
            "text": text[:128].strip(),
            "confidence": max(0.0, min(1.0, confidence)),
            "x": left,
            "y": top,
            "width": max(0, right - left),
            "height": max(0, bottom - top),
        })
        texts.append(text.strip())
        confidences.append(max(0.0, min(1.0, confidence)))
        if len(boxes) >= MAX_BOXES:
            break
    return {
        "backend": "rapidocr-onnxruntime-1.4.4",
        "text": " ".join(texts)[:MAX_TEXT],
        "confidence": fmean(confidences) if confidences else 0.0,
        "boxes": boxes,
    }


def main() -> None:
    intra = bounded_int("HERMES_OCR_THREADS", default_ocr_threads(), 1, min(4, available_cpus()))
    inter = 1
    os.environ["OMP_NUM_THREADS"] = str(intra)
    os.environ["OPENBLAS_NUM_THREADS"] = str(intra)
    os.environ["MKL_NUM_THREADS"] = str(intra)
    with contextlib.redirect_stdout(sys.stderr):
        import cv2
        from rapidocr_onnxruntime import RapidOCR

    cv2.setNumThreads(1)
    cv2.ocl.setUseOpenCL(False)
    with contextlib.redirect_stdout(sys.stderr):
        engine = RapidOCR(
            intra_op_num_threads=intra,
            inter_op_num_threads=inter,
            use_dml=False,
            print_verbose=False,
        )
    while True:
        payload = read_frame()
        if payload is None:
            return
        with contextlib.redirect_stdout(sys.stderr):
            response = recognize(engine, payload)
        write_frame(response)


if __name__ == "__main__":
    main()
