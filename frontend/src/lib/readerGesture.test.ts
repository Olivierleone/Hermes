import { describe, expect, it } from "vitest";
import {
  resolveReaderGesture,
  type ReaderGesture,
} from "./readerGesture";

const base: ReaderGesture = {
  dx: -100,
  dy: 0,
  duration: 200,
  multitouch: false,
  zoom: 100,
  vertical: false,
  overflow: false,
  direction: "ltr",
};

describe("reader touch navigation", () => {
  it.each([
    [-100, "ltr", "forward"],
    [100, "ltr", "backward"],
    [-100, "rtl", "backward"],
    [100, "rtl", "forward"],
  ] as const)("maps swipe %s in %s", (dx, direction, expected) => {
    expect(resolveReaderGesture({
      ...base, dx, direction,
    })).toBe(expected);
  });

  it.each([
    { vertical: true },
    { zoom: 125 },
    { overflow: true },
    { multitouch: true },
    { duration: 701 },
    { duration: -1 },
    { dx: -40 },
    { dy: 90 },
    { dx: NaN },
    { dy: Infinity },
    { zoom: NaN },
  ])("rejects unsafe gesture %j", changes => {
    expect(resolveReaderGesture({
      ...base, ...changes,
    })).toBeNull();
  });

  it("accepts a stationary tap", () => {
    expect(resolveReaderGesture({
      ...base, dx: 3, dy: 4,
    })).toBe("tap");
  });

  it("allows a tap in vertical mode", () => {
    expect(resolveReaderGesture({
      ...base, dx: 0, vertical: true,
    })).toBe("tap");
  });

  it("allows a tap while zoomed", () => {
    expect(resolveReaderGesture({
      ...base, dx: 0, zoom: 200,
    })).toBe("tap");
  });

  it("rejects a long press", () => {
    expect(resolveReaderGesture({
      ...base, dx: 0, duration: 900,
    })).toBeNull();
  });

  it("accepts the minimum swipe distance", () => {
    expect(resolveReaderGesture({
      ...base, dx: -60,
    })).toBe("forward");
  });

  it("rejects a multitouch tap", () => {
    expect(resolveReaderGesture({
      ...base, dx: 0, multitouch: true,
    })).toBeNull();
  });
});
