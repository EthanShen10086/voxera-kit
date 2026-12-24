import { resetApiFixtures } from "./api";
import { resetSessionFixtures } from "./session";
import { resetUserFixtures } from "./user";

/** Resets all fixture counters. */
export function resetFixtures(): void {
  resetUserFixtures();
  resetSessionFixtures();
  resetApiFixtures();
}
