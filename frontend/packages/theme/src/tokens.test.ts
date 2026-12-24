import { describe, expect, it } from "vitest";

import { lightPreset } from "./presets/light";
import { defaultTokens } from "./tokens";

describe("theme tokens", () => {
  it("defines a primary color scale", () => {
    expect(defaultTokens.colors.primary.main).toBe("#6366f1");
  });

  it("ships a light preset backed by default tokens", () => {
    expect(lightPreset.name).toBe("light");
    expect(lightPreset.tokens).toEqual(defaultTokens);
  });
});
