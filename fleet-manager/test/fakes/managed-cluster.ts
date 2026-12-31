import { CLAIM_LABEL } from "@/lib/labels";
import type { KubeObject } from "@/lib/write/types";

/** managedCluster is a CamundaCluster that its claim of the same name made, as the backup actions need one. */
export function managedCluster(namespace: string, name: string): KubeObject {
  return {
    apiVersion: "core.camunda.io/v1",
    kind: "CamundaCluster",
    metadata: { namespace, name, labels: { [CLAIM_LABEL]: name } },
  };
}
