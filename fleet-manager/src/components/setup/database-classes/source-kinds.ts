import type { KindName } from "@/lib/k8s/kinds";
import type { ClassSources } from "./sources";

/** CLASS_SOURCE_KINDS is the kind of each list of ClassSources. */
export const CLASS_SOURCE_KINDS = {
  classes: "DatabaseServerClass",
  servers: "DatabaseServer",
  settings: "CloudNativePGSettings",
} as const satisfies Record<keyof ClassSources, KindName>;
