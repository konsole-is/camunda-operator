"use server";

import { requireAction } from "@/lib/auth/access";
import {
  type Settings,
  type TestResult,
  testGit,
  testPrometheus,
  updateSettings,
} from "@/lib/settings";
import type { WriteResult } from "@/lib/write/types";

/** saveSettings saves patch when the settings still have resourceVersion. */
export async function saveSettings(
  patch: Partial<Settings>,
  resourceVersion: string,
): Promise<WriteResult> {
  const person = await requireAction("admin");
  return updateSettings(person, patch, resourceVersion);
}

/** testGitConnection tests the saved Git settings. */
export async function testGitConnection(): Promise<TestResult> {
  await requireAction("admin");
  return testGit();
}

/** testPrometheusQuery tests the saved Prometheus settings. */
export async function testPrometheusQuery(): Promise<TestResult> {
  await requireAction("admin");
  return testPrometheus();
}
