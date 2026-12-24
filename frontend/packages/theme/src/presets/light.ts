import type { ThemePreset } from "../types";
import { defaultTokens } from "../tokens";

/** Light theme preset – the default theme using the standard token palette. */
export const lightPreset: ThemePreset = {
  name: "light",
  tokens: { ...defaultTokens },
};
