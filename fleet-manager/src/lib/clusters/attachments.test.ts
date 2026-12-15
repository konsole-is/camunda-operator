import { describe, expect, it } from "vitest";
import {
  MANAGEMENT_AUTH_CONFIGS_UNREAD,
  NO_MANAGEMENT_AUTH_CONFIG,
  OPTIMIZE_NEEDS_SEARCH,
  SCHEDULE_NEEDS_BACKUP_STORAGE,
  optimizeBlocked,
  scheduleBlocked,
} from "./attachments";

describe("optimizeBlocked", () => {
  it("refuses Optimize without search storage, also when the type is not known", () => {
    expect(optimizeBlocked("rdbms", ["central"])).toBe(OPTIMIZE_NEEDS_SEARCH);
    expect(optimizeBlocked(undefined, ["central"])).toBe(OPTIMIZE_NEEDS_SEARCH);
  });

  it("refuses Optimize without a ManagementAuthConfig", () => {
    expect(optimizeBlocked("search", [])).toBe(NO_MANAGEMENT_AUTH_CONFIG);
  });

  it("says that the ManagementAuthConfigs could not be read, not that none exists", () => {
    expect(optimizeBlocked("search", [], true)).toBe(
      MANAGEMENT_AUTH_CONFIGS_UNREAD,
    );
    expect(optimizeBlocked("rdbms", [], true)).toBe(OPTIMIZE_NEEDS_SEARCH);
  });

  it("allows Optimize with search storage and a ManagementAuthConfig", () => {
    expect(optimizeBlocked("search", ["central"])).toBeUndefined();
  });
});

describe("scheduleBlocked", () => {
  it("needs a backup storage option", () => {
    expect(scheduleBlocked(false)).toBe(SCHEDULE_NEEDS_BACKUP_STORAGE);
    expect(scheduleBlocked(true)).toBeUndefined();
  });
});
