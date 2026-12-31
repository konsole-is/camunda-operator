import "server-only";
import { clusterOptimize } from "@/components/cluster/optimize";
import {
  type PlaneCardId,
  planeCardSelector,
} from "@/components/planes/plane-cards";
import type { Resource } from "@/lib/k8s/kinds";
import { list } from "@/lib/k8s/read";
import { parseSelector } from "@/lib/k8s/selector";
import {
  CLUSTER_LABEL,
  MANAGEMENT_CLUSTER_LABEL,
  PLANE_COMPONENTS,
} from "@/lib/labels";
import { ownerName } from "@/lib/labels/owner-name";
import { appNamespace, appServiceName } from "@/lib/settings/keys";
import { controllerPods, requestPods } from "./kube";
import { coreQueries } from "./queries";
import { componentPodSelector } from "./selectors";
import type { MetricsComponent } from "./types";

type Pod = Resource<"Pod">;

const CLUSTER_COMPONENTS = Object.keys(coreQueries) as MetricsComponent[];
const PLANE_CARDS = Object.keys(PLANE_COMPONENTS) as Exclude<
  PlaneCardId,
  "identityProvider"
>[];

/**
 * isShownPod says whether pod belongs to a live object that the app shows:
 * as a component, enabled or not, of a CamundaCluster, its CamundaOptimize,
 * or a CamundaManagementCluster, as a pod of a PluginRequest, or as the
 * controller of a PluginRegistration. The pod of the fleet manager never
 * does.
 */
export async function isShownPod(pod: Pod): Promise<boolean> {
  if (isFleetManager(pod)) return false;
  return (
    (await isClusterPod(pod)) ||
    (await isPlanePod(pod)) ||
    (await isRequestPod(pod)) ||
    (await isControllerPod(pod))
  );
}

// The chart gives the ServiceAccount and the Service of the fleet manager
// the same name.
function isFleetManager(pod: Pod): boolean {
  const account = appServiceName();
  return (
    account !== undefined &&
    pod.spec?.serviceAccountName === account &&
    pod.metadata?.namespace === appNamespace()
  );
}

async function isClusterPod(pod: Pod): Promise<boolean> {
  const inNamespace = { namespace: pod.metadata?.namespace };
  const [clusters, optimizes] = await Promise.all([
    list("CamundaCluster", inNamespace),
    list("CamundaOptimize", inNamespace),
  ]);
  return clusters.some((cluster) => {
    const name = cluster.metadata?.name ?? "";
    const optimizeUid = clusterOptimize(name, optimizes)?.metadata?.uid;
    return CLUSTER_COMPONENTS.some(
      (component) =>
        (component !== "optimize" || optimizeUid !== undefined) &&
        selects(
          componentPodSelector(
            `${CLUSTER_LABEL}=${ownerName(name)}`,
            component,
            optimizeUid,
          ),
          pod,
        ),
    );
  });
}

async function isPlanePod(pod: Pod): Promise<boolean> {
  const planes = await list("CamundaManagementCluster", {
    namespace: pod.metadata?.namespace,
  });
  return planes.some((plane) => {
    const owner = ownerName(plane.metadata?.name ?? "");
    return PLANE_CARDS.some((id) =>
      selects(
        planeCardSelector(`${MANAGEMENT_CLUSTER_LABEL}=${owner}`, id),
        pod,
      ),
    );
  });
}

async function isRequestPod(pod: Pod): Promise<boolean> {
  const requests = await list("PluginRequest", {
    namespace: pod.metadata?.namespace,
  });
  const names = await Promise.all(
    // A plugin can write a selector that is not valid. It selects no pod.
    requests.map((request) => requestPods(request).catch(() => [])),
  );
  return names.flat().includes(pod.metadata?.name ?? "");
}

async function isControllerPod(pod: Pod): Promise<boolean> {
  const { namespace, name } = pod.metadata ?? {};
  const registrations = (await list("PluginRegistration")).filter(
    (r) => r.spec.serviceAccount.namespace === namespace,
  );
  const pods = await Promise.all(registrations.map(controllerPods));
  return pods.flat().some((p) => p.metadata?.name === name);
}

function selects(selector: string, pod: Pod): boolean {
  return parseSelector(selector)(pod.metadata?.labels);
}
