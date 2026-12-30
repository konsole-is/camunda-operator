import type { ManagementRelease, PlaneVersionField } from "./versions";

type Spec = ManagementRelease["spec"];
type ProcessEnv = Pick<Spec["identity"], "extraEnv" | "extraEnvFrom">;
export type Process = {
  app: PlaneVersionField;
  service?: "restapi" | "websockets";
  image: keyof NonNullable<Spec["images"]>;
  label: string;
};

export const PROCESSES: readonly Process[] = [
  { app: "identity", image: "identity", label: "Identity" },
  { app: "keycloak", image: "keycloak", label: "Keycloak" },
  { app: "console", image: "console", label: "Console" },
  {
    app: "webModeler",
    service: "restapi",
    image: "webModelerRestapi",
    label: "Web Modeler REST API",
  },
  {
    app: "webModeler",
    service: "websockets",
    image: "webModelerWebsockets",
    label: "Web Modeler WebSockets",
  },
  {
    app: "hub",
    service: "restapi",
    image: "hubRestapi",
    label: "Hub REST API",
  },
  {
    app: "hub",
    service: "websockets",
    image: "hubWebsockets",
    label: "Hub WebSockets",
  },
];

export function envOf(spec: Spec, { app, service }: Process): ProcessEnv {
  if (app === "hub" || app === "webModeler") return spec[app]?.[service!] ?? {};
  return spec[app] ?? {};
}
