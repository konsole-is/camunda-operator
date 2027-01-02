import { useState } from "react";
import { stringify } from "yaml";
import { Check as Done, ChevronRight } from "lucide-react";
import { claimNameErrors, searchServerNameErrors } from "@/lib/claims/names";
import { adminErrors } from "@/lib/planes/components";
import { EMPTY_PLANE_DRAFT } from "@/lib/planes/draft";
import {
  externalKeycloakErrors,
  externalKeycloakSpecOf,
} from "@/lib/planes/identity";
import { cn } from "@/lib/utils";
import { Facts } from "./dashboard-parts";
import { busyFleet } from "./fixtures";
import { planes } from "./planes-preview";
import {
  scheduleError,
  standardSchedule,
  versions,
  releaseName,
} from "./settings-data";
import {
  actions,
  Check,
  columns,
  Field,
  fields,
  Heading,
  Notice,
  Panel,
  tab,
  tabs,
} from "./operations-parts";
import { oidcLabel } from "./operations-plane";
import styles from "./dashboard.module.css";

const stages = [
  "Environment and name",
  "Storage and access",
  "Cluster settings",
  "Attachments",
  "Review",
];
const planeStages = [
  "Basics",
  "Environments served",
  "Components and versions",
  "Storage and access",
  "Review",
];
const identities = [
  "Keycloak, run by this plane",
  "External Keycloak",
  oidcLabel,
];
const namespaces = new Set([
  "platform",
  "platform-staging",
  "team-orders-staging",
  ...busyFleet.map((c) => c.namespace),
]);

export function Create({ plane }: { plane: boolean }) {
  const steps = plane ? planeStages : stages;
  const [step, go] = useState(0);
  const [sent, setSent] = useState(false);
  const [git, setGit] = useState(false);
  const [name, setName] = useState(plane ? "plane-east" : "orders-east");
  const [newNamespace, setNewNamespace] = useState(false);
  const [environment, setEnvironment] = useState("Production");
  const [preset, setPreset] = useState("medium");
  const [identity, setIdentity] = useState(identities[0]);
  const [selector, setSelector] = useState("All clusters");
  const [version, setVersion] = useState(plane ? "standard" : versions[0]);
  const [standalone, setStandalone] = useState(false);
  const [replicas, setReplicas] = useState("2");
  const [storage, setStorage] = useState(
    plane ? "PostgreSQL" : "Elasticsearch",
  );
  const [bucket, setBucket] = useState("acme-backups");
  const [policy, setPolicy] = useState("Keep the resources");
  const [access, setAccess] = useState("Gateway");
  const [optimize, setOptimize] = useState(false);
  const [scheduled, setScheduled] = useState(true);
  const [cron, setCron] = useState(standardSchedule.schedule);
  const [consoleEnabled, setConsole] = useState(true);
  const [admin, setAdmin] = useState("operator");
  const [adminEmail, setEmail] = useState("operator@example.com");
  const [provider, setProvider] = useState("https://sso.example.com/auth");
  const oidc = identity === oidcLabel;
  const external = identity === identities[1];
  const search = storage === "Elasticsearch";
  const enabled = bucket !== "None";
  const namespace =
    (plane ? "platform" : "team-orders") +
    (environment === "Staging" ? "-staging" : "");
  const keycloak = {
    url: provider,
    realm: "camunda",
    adminSecret: "keycloak-admin",
  };
  const ns = newNamespace ? name : namespace;
  const review = step === 4;
  const secondary = search ? "search-server" : "database-server";
  const isStorage = step === (plane ? 3 : 1);
  const storageOptions = plane
    ? ["PostgreSQL"]
    : ["Elasticsearch", "PostgreSQL"];
  function stepError() {
    if (step === 0) {
      const taken = plane
        ? ns === "platform"
          ? planes
          : []
        : busyFleet.filter((c) => c.namespace === ns);
      const invalid = claimNameErrors(
        name,
        taken.map((c) => c.name),
      )[0];
      if (invalid) return invalid;
      if (newNamespace && namespaces.has(ns))
        return `The namespace ${ns} already exists.`;
      if (plane && planes.some((p) => p.name === name))
        return `Another plane already writes the contract ${name}. Choose another name.`;
      if (plane && external)
        return externalKeycloakErrors(keycloak)[0]?.message;
    }
    if (isStorage && !plane) {
      const invalid = searchServerNameErrors(name, [
        { section: "secondary-storage", registration: secondary },
      ])[0];
      if (invalid) return invalid;
      if (bucket === "Restricted bucket")
        return "The backup plugin has no write grant for this bucket. Choose another bucket.";
    }
    if (step === 2) {
      if (plane)
        return adminErrors({
          ...EMPTY_PLANE_DRAFT,
          mode: oidc ? "oidc" : external ? "externalKeycloak" : "keycloak",
          admin: {
            username: admin.trim(),
            email: adminEmail,
            claimName: "sub",
            claimValue: admin.trim(),
          },
        })[0];
      if (!/^[1-6]$/.test(replicas))
        return "Choose 1 to 6 gateway replicas for this preview.";
    }
    if (!plane && step === 3 && scheduled && enabled)
      return scheduleError(cron);
  }
  const error = stepError();
  const claim = {
    apiVersion: "fleet.camunda.io/v1alpha1",
    kind: plane ? "CamundaManagementClusterClaim" : "CamundaClusterClaim",
    metadata: { name, namespace: ns },
    spec: {
      releaseRef: plane ? version : releaseName(version),
      platformConfigRef: "sso",
      deletionPolicy: policy === "Keep the resources" ? "Orphan" : "Delete",
      plugins: [
        {
          section: plane ? "management-database" : "secondary-storage",
          registration: plane ? "management-database-server" : secondary,
          parameters: { class: search ? "eck" : "cloudnative-pg" },
        },
        ...(!plane && enabled
          ? [
              {
                section: "backup-storage",
                registration: "existing-bucket",
                parameters: { name: bucket },
              },
            ]
          : []),
        ...(access === "Gateway"
          ? [{ section: "access", registration: "gateway-access" }]
          : []),
      ],
      ...(plane
        ? {
            environments: [environment.toLowerCase()],
            clusterSelector:
              selector === "All clusters"
                ? {}
                : { matchLabels: { team: "orders" } },
            management: {
              identityProvider: oidc
                ? { oidc: {} }
                : external
                  ? {
                      externalKeycloak: externalKeycloakSpecOf(keycloak),
                    }
                  : { keycloak: {} },
              identity: {
                admin: oidc
                  ? { claimName: "sub", claimValue: admin }
                  : {
                      username: admin,
                      ...(adminEmail && { email: adminEmail }),
                    },
              },
              ...(consoleEnabled && { console: {} }),
            },
          }
        : {
            presetRef: preset,
            cluster: {
              gateway: { replicas: Number(replicas) },
              ...(standalone && { operate: { mode: "Standalone" } }),
            },
            attachments: {
              ...(scheduled &&
                enabled && {
                  backupSchedule: { ...standardSchedule, schedule: cron },
                }),
              ...(optimize &&
                search && {
                  optimize: { managementAuthConfigRef: "plane-production" },
                }),
            },
          }),
    },
  };
  if (sent)
    return (
      <>
        <Heading>{name}</Heading>
        <Panel title={git ? "Git activity" : "Creation progress"}>
          <p role="status">
            {git
              ? "Pushed to Git. Waiting for GitOps to apply the claim."
              : "Claim submitted. Waiting for the operator."}
          </p>
          {!git && (
            <Facts
              facts={[
                ["Environment and policy", "Ready"],
                [plane ? "Databases" : "Secondary storage", "Provisioning"],
                ["Access", access === "Gateway" ? "Waiting" : "Disabled"],
                [plane ? "Management cluster" : "Cluster", "Waiting"],
                ...(!plane
                  ? [["Attachments", "Waiting"] as [string, string]]
                  : []),
              ]}
            />
          )}
          <button
            className={styles.control}
            onClick={() => {
              setSent(false);
              go(0);
            }}
          >
            Back to example
          </button>
        </Panel>
      </>
    );
  return (
    <>
      <Heading tools={<span className="text-muted">Step {step + 1} of 5</span>}>
        {plane ? "New management plane" : "New cluster"}
      </Heading>
      <div role="group" aria-label="Creation steps" className={tabs}>
        {steps.map((label, i) =>
          i > step ? (
            <span
              key={label}
              className="flex min-h-10 items-center text-sm text-muted"
            >
              {i + 1} {label}
            </span>
          ) : (
            <button
              className={cn(tab, "flex items-center gap-1.5")}
              key={label}
              aria-pressed={i === step}
              onClick={() => go(i)}
            >
              {i < step ? <Done size={15} /> : i + 1} {label}
            </button>
          ),
        )}
      </div>
      <div className={columns}>
        <Panel title={steps[step]}>
          {step === 0 && (
            <>
              <div className={fields}>
                <Field
                  label="Environment"
                  value={environment}
                  options={["Production", "Staging"]}
                  onChange={setEnvironment}
                />
                <Field label="Name" value={name} onChange={setName} />
                <Field
                  label="Namespace"
                  value={newNamespace ? "Create a namespace" : namespace}
                  options={[namespace, "Create a namespace"]}
                  onChange={(value) => setNewNamespace(value !== namespace)}
                />
                {plane ? (
                  <Field
                    label="Where users sign in"
                    value={identity}
                    options={identities}
                    onChange={setIdentity}
                  />
                ) : (
                  <Field
                    label="Preset"
                    value={preset}
                    options={["medium", "large"]}
                    onChange={setPreset}
                  />
                )}
              </div>
              {newNamespace && (
                <Notice>The operator will use the new namespace {name}.</Notice>
              )}
              {plane && external && (
                <>
                  <Field
                    label="Keycloak URL"
                    value={provider}
                    onChange={setProvider}
                  />
                  <p>
                    Realm · camunda · Administrator credentials Secret ·
                    keycloak-admin
                  </p>
                </>
              )}
              <p className="text-[13px] text-muted">
                Development is unavailable. The environment has no approved
                release.
              </p>
            </>
          )}
          {isStorage && (
            <>
              <div className={fields}>
                <Field
                  label={plane ? "Databases" : "Secondary storage"}
                  value={storage}
                  options={storageOptions}
                  onChange={setStorage}
                />
                <Field
                  label="Access"
                  value={access}
                  options={plane ? ["Gateway"] : ["Gateway", "Internal only"]}
                  onChange={setAccess}
                />
                {!plane && (
                  <Field
                    label="Backup storage"
                    value={bucket}
                    options={["acme-backups", "Restricted bucket", "None"]}
                    onChange={setBucket}
                  />
                )}
                <Field
                  label="Deletion policy"
                  value={policy}
                  options={["Keep the resources", "Delete the resources"]}
                  onChange={setPolicy}
                />
              </div>
              <p className="text-muted">
                Environment default · {search ? "ECK" : "CloudNativePG"} · 3
                instances · 20 GiB each
              </p>
              {!plane && enabled && (
                <Notice>
                  The backup plugin needs read and write grants for {bucket}.
                </Notice>
              )}
            </>
          )}
          {plane && step === 1 && (
            <>
              <p>Serve clusters in {environment}.</p>
              <Field
                label="Cluster labels"
                value={selector}
                options={["All clusters", "team=orders"]}
                onChange={setSelector}
              />
              <Notice>
                Expected clusters ·{" "}
                {environment === "Staging"
                  ? "No matches"
                  : selector === "All clusters"
                    ? "orders, returns and payments"
                    : "orders"}
              </Notice>
            </>
          )}
          {step === 2 &&
            (plane ? (
              <>
                <Field
                  label="Management release"
                  options={["standard", "next"]}
                  value={version}
                  onChange={setVersion}
                />
                <p>
                  Management Identity ·{" "}
                  {version === "standard" ? "8.9.23" : "8.9.24"} · PostgreSQL 17
                </p>
                <Field
                  label={oidc ? "First administrator · sub" : "Username"}
                  value={admin}
                  onChange={setAdmin}
                />
                {!oidc && (
                  <Field label="Email" value={adminEmail} onChange={setEmail} />
                )}
                <Check checked={consoleEnabled} onChange={setConsole}>
                  Enable Console
                </Check>
              </>
            ) : (
              <>
                <div className={fields}>
                  <Field
                    label="Release"
                    options={versions}
                    value={version}
                    onChange={setVersion}
                  />
                  <Field
                    label="Gateway replicas"
                    type="number"
                    value={replicas}
                    onChange={setReplicas}
                  />
                </div>
                <Check checked={standalone} onChange={setStandalone}>
                  Run Operate outside Gateway
                </Check>
                <p className="text-muted">
                  The storage option sets the volume class. You cannot override
                  it here.
                </p>
              </>
            ))}
          {!plane && step === 3 && (
            <>
              <Check
                checked={optimize && search}
                disabled={!search}
                onChange={setOptimize}
              >
                Attach Optimize
              </Check>
              <p className="text-muted">
                {search
                  ? "Identity contract · plane-production"
                  : "Optimize needs a search engine."}
              </p>
              <Check
                checked={scheduled && enabled}
                disabled={!enabled}
                onChange={setScheduled}
              >
                Back up on a schedule
              </Check>
              {!enabled ? (
                <p>Choose backup storage first.</p>
              ) : (
                scheduled && (
                  <Field
                    label="Schedule (cron, UTC)"
                    value={cron}
                    onChange={setCron}
                  />
                )
              )}
            </>
          )}
          {review && (
            <>
              <Notice>
                {newNamespace
                  ? "The API checks the claim after the namespace exists."
                  : "The sample claim passed the preflight checks."}
              </Notice>
              <Check checked={git} onChange={setGit}>
                Use Git
              </Check>
              <pre
                tabIndex={0}
                aria-label="Proposed claim"
                className="max-h-96 overflow-auto rounded-lg bg-bg p-4 text-[13px]"
              >
                {stringify(claim)}
              </pre>
            </>
          )}
          {error && <Notice error>{error}</Notice>}
          <div
            className={cn(actions, "justify-end border-t border-divider pt-4")}
          >
            {step > 0 && (
              <button className={styles.control} onClick={() => go(step - 1)}>
                Back
              </button>
            )}
            <button
              className={styles.primary}
              disabled={!!error}
              onClick={() => (review ? setSent(true) : go(step + 1))}
            >
              {review ? (git ? "Push to Git" : "Create") : "Next"}
              <ChevronRight size={16} />
            </button>
          </div>
        </Panel>
        <Panel title="Proposed configuration">
          <Facts
            facts={[
              ["Environment", environment],
              ["Namespace", ns],
              ["Name", name],
              ["Platform config", "sso"],
              [plane ? "Sign-in" : "Preset", plane ? identity : preset],
              ["Release", version],
              ["Storage", storage],
              ["Access", access],
            ]}
          />
          {!plane && (
            <p className="border-t border-divider pt-4 text-[13px] text-muted">
              {preset === "medium"
                ? "3 brokers · 6 partitions"
                : "6 brokers · 12 partitions"}{" "}
              · Operate {standalone ? "standalone" : "in Gateway"}
            </p>
          )}
        </Panel>
      </div>
    </>
  );
}
