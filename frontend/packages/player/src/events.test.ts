import { describe, expect, it } from "vitest";

import { PlayerEvent } from "./events";

describe("PlayerEvent", () => {
  it("includes play and pause events", () => {
    expect(PlayerEvent.Play).toBe("play");
    expect(PlayerEvent.Pause).toBe("pause");
  });
});
