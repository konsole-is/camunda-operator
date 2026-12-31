import type { ClaimCondition } from "@/lib/session/precheck";

/** currentCondition ignores old status while the operator catches up with an edit. */
export function currentCondition(
  object: {
    metadata: { generation?: number };
    status?: {
      observedGeneration?: number;
      conditions?: readonly ClaimCondition[];
    };
  },
  type = "Ready",
): ClaimCondition | undefined {
  const generation = object.metadata.generation;
  const observed = object.status?.observedGeneration;
  if (
    generation === undefined ||
    (observed !== undefined && observed !== generation)
  )
    return;
  return object.status?.conditions?.find(
    (c) => c.type === type && (c.observedGeneration ?? observed) === generation,
  );
}
