import type { CoreCamundaManagementClusterConditionType } from "@/generated/conditions";
import type { PlacementMap } from "./placement";

export const MANAGEMENT_CLUSTER_PLACEMENT: PlacementMap<CoreCamundaManagementClusterConditionType> =
  {
    Ready: "header",
    KeycloakReady: "keycloak",
    IdentityReady: "identity",
    ConsoleReady: "console",
    WebModelerReady: "webModeler",
    // TODO(#830): give Hub a card of the plane page and place HubReady there.
    HubReady: "resource",
    SecretsReady: "resource",
    MirroredSecretsReady: "resource",
    DisruptionBudgetsReady: "resource",
    ServiceAccountsReady: "resource",
    ManagementAuthReady: "resource",
    OptimizeCallbacksReady: "resource",
  };
