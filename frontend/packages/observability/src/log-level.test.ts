import { describe, expect, it } from "vitest";

import { LogLevel } from "./types";

describe("LogLevel", () => {
  it("defines severity ordering", () => {
    expect(LogLevel.Error).toBeGreaterThan(LogLevel.Info);
  });
});
