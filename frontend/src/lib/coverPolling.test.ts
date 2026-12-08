import { describe, expect, it } from "vitest";
import {
  coverPollDelay,
  MAX_COVER_CHECKS,
} from "./coverPolling";

// Verify bounded polling delays and request frequency.
describe("Cover polling policy", () => {
  it("starts with a one-second delay", () => {
    expect(coverPollDelay(0, 0)).toBe(1000);
  });

  it("increases delays between checks", () => {
    expect(coverPollDelay(1, 0)).toBe(1500);
    expect(coverPollDelay(2, 0)).toBe(2250);
    expect(coverPollDelay(3, 0)).toBe(3375);
  });

  it("caps the base delay at ten seconds", () => {
    expect(coverPollDelay(100, 0)).toBe(10000);
  });

  it("adds bounded jitter", () => {
    expect(coverPollDelay(0, 0.5)).toBe(1250);
    expect(coverPollDelay(0, 1)).toBe(1500);
  });

  it("clamps negative attempts", () => {
    expect(coverPollDelay(-1, 0)).toBe(1000);
  });

  it("clamps invalid jitter ranges", () => {
    expect(coverPollDelay(0, -1)).toBe(1000);
    expect(coverPollDelay(0, 2)).toBe(1500);
  });

  it("limits automatic checks", () => {
    expect(MAX_COVER_CHECKS).toBe(30);
  });
});
