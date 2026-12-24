import type { CreateFakerOptions, FakerPort } from "./port";
import { createFakerJSAdapter } from "./fakerjs";
import { createLightweightFaker } from "./lightweight";

/** Creates a pluggable faker; defaults to fakerjs, falls back to lightweight. */
export function createFaker(options: CreateFakerOptions = {}): FakerPort {
  const provider = options.provider ?? "fakerjs";
  if (provider === "lightweight") {
    return createLightweightFaker(options.seed ?? 42);
  }
  try {
    return createFakerJSAdapter(options.seed);
  } catch {
    return createLightweightFaker(options.seed ?? 42);
  }
}
