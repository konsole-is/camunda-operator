import { useId, useState } from "react";
import { cn } from "@/lib/utils";
import { gitBase } from "@/lib/git-layout";
import { KindMap } from "@/lib/k8s/kinds";
import type { Settings, SettingKey } from "@/lib/settings";
import { GitLayoutPreview } from "../setup/git-layout-preview";
import { AccessSection } from "../setup/access-section";
import { PermissionsTable } from "../setup/permissions-table";
import { MetricsServerLine } from "../setup/metrics-server-line";
import { Dropdown } from "./dropdown";
import { ResourceEditor, ResourcePanel } from "./workspace-resources";
import type { Scenario } from "./workspace";
import styles from "./dashboard.module.css";

const defaults: Settings = {
  kubernetesClusterName: "prod-eu",
  "git.repository": "https://git.example.com/platform/fleet.git",
  "git.branch": "main",
  "git.path": "clusters/prod",
  "git.credentialsSecretRef": "fleet-git",
  "prometheus.url": "https://metrics.example.com",
  "prometheus.credentialsSecretRef": "fleet-metrics",
};
function permissionRules(scenario: Scenario) {
  const rules = [
    {
      apiGroups: [""],
      resources: ["configmaps"],
      resourceNames: ["fleet-manager-settings"],
      verbs: scenario === "Read only" ? ["get"] : ["get", "patch", "update"],
    },
    {
      apiGroups: [""],
      resources: ["secrets"],
      resourceNames: [],
      verbs: scenario === "Partial" ? ["get"] : ["get", "list", "watch"],
    },
  ];
  return scenario === "Unreadable"
    ? rules.filter((rule) => !rule.resources.includes("configmaps"))
    : rules;
}
const secrets = [
  "None",
  "fleet-git",
  "fleet-metrics",
  ...Array.from(
    { length: 24 },
    (_, i) => "platform-service-" + String(i + 1).padStart(2, "0"),
  ),
];

function invalidAddress(value: string) {
  const url = URL.parse(value);
  return (
    !url ||
    !["https:", "http:"].includes(url.protocol) ||
    !!url.username ||
    !!url.password
  );
}

function Access({ local, scenario }: { local: boolean; scenario: Scenario }) {
  const partial = scenario === "Partial";
  return (
    <>
      <ResourcePanel title="Access">
        {local ? (
          <AccessSection namespace="fleet" serviceName="fleet-manager" />
        ) : (
          <>
            <p>
              Sign in at <code className="text-[13px]">fleet.example.com</code>.
            </p>
            <p className="text-muted">
              Admins manage Setup. Cluster managers manage clusters and
              management planes.
            </p>
          </>
        )}
      </ResourcePanel>
      <ResourcePanel title="Live CPU and memory">
        <MetricsServerLine
          state={partial ? { error: "Request timed out." } : { found: true }}
        />
      </ResourcePanel>
      <ResourcePanel title="Permissions">
        <p className="text-muted">
          The chart sets Fleet Manager permissions in the fleet namespace.
        </p>
        <PermissionsTable
          permissions={{
            rules: permissionRules(scenario),
            incomplete: partial,
          }}
        />
      </ResourcePanel>
    </>
  );
}

export function useWorkspaceSettings(scenario: Scenario) {
  const [saved, save] = useState(() =>
    scenario === "Direct" ? { ...defaults, "git.repository": "" } : defaults,
  );
  const [draft, setDraft] = useState(() =>
    scenario === "Expired"
      ? { ...defaults, "git.branch": "release" }
      : defaults,
  );
  const [git, setGit] = useState(!!saved["git.repository"]);
  const [result, report] = useState("");
  const [conflict, setConflict] = useState(scenario === "Conflict");
  return {
    saved,
    save,
    draft,
    setDraft,
    git,
    setGit,
    result,
    report,
    conflict,
    setConflict,
  };
}

export function WorkspaceSettings({
  settings,
  scenario,
  local,
  retry,
}: {
  settings: ReturnType<typeof useWorkspaceSettings>;
  scenario: Scenario;
  local: boolean;
  retry: () => void;
}) {
  const id = useId();
  const {
    saved,
    save,
    draft,
    setDraft,
    git,
    setGit,
    result,
    report,
    conflict,
    setConflict,
  } = settings;
  const partial = scenario === "Partial";
  const expired = scenario === "Expired";
  const locked = scenario === "Read only" || expired;
  const values = {
    ...draft,
    "git.repository": git ? draft["git.repository"] : "",
  };
  const dirty = Object.entries(saved).some(
    ([key, value]) => values[key as SettingKey] !== value,
  );
  const errors: Partial<Settings> = {};
  if (git && invalidAddress(values["git.repository"]))
    errors["git.repository"] = "Enter a repository URL without credentials.";
  if (values["prometheus.url"] && invalidAddress(values["prometheus.url"]))
    errors["prometheus.url"] = "Enter a Prometheus URL without credentials.";
  if (git && gitBase(values["git.path"]) === undefined)
    errors["git.path"] = "Enter a folder inside the repository.";
  function change(key: SettingKey, value: string) {
    setDraft({ ...draft, [key]: value });
    report("");
  }
  function field(label: string, key: SettingKey) {
    const secret = key.endsWith("SecretRef");
    return (
      <div className="grid min-w-0 gap-1">
        {secret ? (
          <>
            <p className="font-medium">{label}</p>
            {locked ? (
              <span className={styles.control}>{draft[key] || "None"}</span>
            ) : (
              <Dropdown
                label={label}
                options={
                  partial ? ["None", saved[key]].filter(Boolean) : secrets
                }
                value={draft[key] || "None"}
                onChange={(value) => change(key, value === "None" ? "" : value)}
              />
            )}
          </>
        ) : (
          <>
            <label className="font-medium" htmlFor={id + key}>
              {label}
            </label>
            <input
              id={id + key}
              className={cn(styles.control, "w-full min-w-0 font-mono")}
              value={draft[key]}
              aria-invalid={!!errors[key]}
              aria-describedby={id + key + "-hint"}
              onChange={(event) => change(key, event.target.value)}
            />
          </>
        )}
        <div id={id + key + "-hint"}>
          <code className="text-xs text-muted">{key}</code>
          {errors[key] && <p className="text-bad">{errors[key]}</p>}
        </div>
      </div>
    );
  }
  function reset() {
    setDraft(saved);
    setGit(!!saved["git.repository"]);
    report("");
  }
  function test(label: string) {
    return (
      <div className="flex flex-wrap items-center gap-2">
        <button
          className={styles.control}
          disabled={dirty || !!Object.keys(errors).length}
          onClick={() => report("Preview only. No request sent.")}
        >
          {label}
        </button>
        {dirty && (
          <p className="text-xs text-muted">
            Save first. Tests use saved settings.
          </p>
        )}
      </div>
    );
  }
  if (scenario === "Unreadable")
    return (
      <>
        <h1>Settings</h1>
        <p role="alert">Cannot read the settings ConfigMap.</p>
        <button className={cn(styles.control, "w-fit")} onClick={retry}>
          Retry
        </button>
        <Access local={local} scenario={scenario} />
      </>
    );
  return (
    <ResourceEditor
      title="Settings"
      description={
        <>
          Fleet Manager saves settings to the{" "}
          <code>fleet-manager-settings</code> ConfigMap, even in Git mode.
        </>
      }
      aside={<Access local={local} scenario={scenario} />}
      dirty={dirty}
      blocked={
        locked
          ? expired
            ? "Sign in again before saving."
            : "Read only · No update permission"
          : Object.values(errors)[0]
      }
      onReset={reset}
      onSave={() => {
        if (conflict) {
          report("conflict");
          return;
        }
        save(values);
        report("Saved the settings in this preview.");
      }}
      feedback={
        result === "conflict" ? (
          <div
            role="alert"
            className="flex flex-wrap items-center gap-2 text-bad"
          >
            Someone changed the ConfigMap. Reload to discard your edits and
            start again.
            <button
              className={styles.control}
              onClick={() => {
                reset();
                setConflict(false);
              }}
            >
              Reload
            </button>
          </div>
        ) : result ? (
          <p role="status">{result}</p>
        ) : undefined
      }
    >
      {partial && (
        <p role="alert" className="text-warn">
          Cannot list Secrets in fleet. Only saved names are available.
        </p>
      )}
      <fieldset disabled={locked} className="grid min-w-0 gap-5">
        <ResourcePanel title="Kubernetes cluster">
          {field("Kubernetes cluster name", "kubernetesClusterName")}
        </ResourcePanel>
        <ResourcePanel title="Write mode">
          <label className="flex min-h-8 items-center gap-2 font-medium">
            <input
              type="checkbox"
              checked={git}
              onChange={(event) => {
                setGit(event.target.checked);
                report("");
              }}
            />
            Git mode
          </label>
          <p className="text-muted">
            {git
              ? "Push resource changes to Git. GitOps applies the files to the cluster."
              : "Write resource changes directly to Kubernetes."}
          </p>
          {git && (
            <>
              {field("Repository", "git.repository")}
              <div className="grid gap-4 @min-[540px]/content:grid-cols-2">
                {field("Branch", "git.branch")}
                {field("Path", "git.path")}
              </div>
              <div className="rounded-lg bg-panel-2 p-3">
                <GitLayoutPreview
                  path={draft["git.path"]}
                  namespaced={KindMap.CamundaClusterClaim}
                  clusterScoped={KindMap.Environment}
                />
              </div>
              {field("Git credentials Secret", "git.credentialsSecretRef")}
              {test("Test the connection")}
            </>
          )}
        </ResourcePanel>
        <ResourcePanel title="Prometheus">
          {field("Prometheus URL", "prometheus.url")}
          {!draft["prometheus.url"] && (
            <p className="text-muted">Charts need a Prometheus URL.</p>
          )}
          {field(
            "Prometheus credentials Secret",
            "prometheus.credentialsSecretRef",
          )}
          {test("Test the query")}
        </ResourcePanel>
      </fieldset>
    </ResourceEditor>
  );
}
