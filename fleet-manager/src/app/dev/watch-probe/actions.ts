"use server";

import { requireAction } from "@/lib/auth/access";

/** ping answers "pong", so the watch check can wait for a server action. */
export async function ping(): Promise<string> {
  await requireAction("cluster-manager");
  return "pong";
}
