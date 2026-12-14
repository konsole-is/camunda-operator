// @vitest-environment jsdom
import {
  cleanup,
  fireEvent,
  render,
  screen,
  waitFor,
  within,
} from "@testing-library/react";
import { useState } from "react";
import { afterEach, describe, expect, it, vi } from "vitest";
import type { SecretRefs } from "@/components/fleet/secret-ref-picker";
import type { PresetKind } from "@/lib/usage";
import { type PresetDraft, presetDraftOf } from "./draft";
import { presetFixtures } from "./fixtures";
import type { PresetObject } from "./kinds";
import { PresetEditor } from "./preset-editor";

afterEach(cleanup);

const fixtures = presetFixtures();

function setup(
  preset: PresetObject,
  secrets: Readonly<Record<string, SecretRefs>> = {},
  draft: PresetDraft = presetDraftOf(preset),
  secretsUnread: readonly string[] = [],
) {
  const drafts = vi.fn<(draft: PresetDraft) => void>();
  const errors = vi.fn<(errors: string[]) => void>();
  function Harness() {
    const [current, setCurrent] = useState(draft);
    return (
      <PresetEditor
        kind={preset.kind as PresetKind}
        draft={current}
        secrets={secrets}
        secretsUnread={secretsUnread}
        onDraft={(update) =>
          setCurrent((d) => {
            const next = update(d);
            drafts(next);
            return next;
          })
        }
        onErrors={errors}
      />
    );
  }
  render(<Harness />);
  return { drafts, errors, last: () => drafts.mock.calls.at(-1)?.[0] };
}

describe("PresetEditor of a cluster preset", () => {
  it("edits a cluster preset field and writes it into the body", async () => {
    const { last } = setup(fixtures.clusterPresets[0]);
    const brokers = screen.getByRole("region", { name: "Brokers settings" });
    const replicas = within(brokers).getByRole("group", { name: "replicas" });
    fireEvent.change(within(replicas).getByRole("spinbutton"), {
      target: { value: "5" },
    });
    await waitFor(() =>
      expect(
        (last()?.body.zeebe as Record<string, unknown> | undefined)?.replicas,
      ).toBe(5),
    );
    expect((last()?.body.zeebe as Record<string, unknown>).partitions).toBe(3);
  });

  it("offers no editor for a field that a preset cannot set", () => {
    setup(fixtures.clusterPresets[0]);
    const general = screen.getByRole("region", { name: "General settings" });
    for (const label of ["platformConfigRef", "version", "presetRef"])
      expect(within(general).queryByLabelText(label)).toBeNull();
    const connectors = screen.getByRole("region", {
      name: "Connectors settings",
    });
    expect(within(connectors).queryByLabelText("version")).toBeNull();
    expect(
      within(connectors).queryByLabelText("serviceAccount.name"),
    ).toBeNull();
  });

  it("refuses an annotation key that Kubernetes refuses, for a web app that the preset does not run standalone", async () => {
    const { drafts } = setup(fixtures.clusterPresets[0]);
    const tasklist = screen.getByRole("region", { name: "Tasklist settings" });
    const annotations = within(tasklist).getAllByRole("group", {
      name: "podAnnotations",
    })[0];
    fireEvent.click(
      within(annotations).getByRole("button", { name: "Add an entry" }),
    );
    fireEvent.change(
      within(annotations).getAllByRole("textbox", { name: "Key" }).at(-1)!,
      { target: { value: "bad key" } },
    );
    expect(
      within(annotations).getByText(
        "Use a valid annotation key, for example example.com/note",
      ),
    ).toBeTruthy();
    expect(
      drafts.mock.calls.some(([d]) =>
        JSON.stringify(d.body).includes("bad key"),
      ),
    ).toBe(false);
  });

  it("removes a field from the preset with its reset link", async () => {
    const { last } = setup(fixtures.clusterPresets[0]);
    const brokers = screen.getByRole("region", { name: "Brokers settings" });
    const replicas = within(brokers).getByRole("group", { name: "replicas" });
    fireEvent.click(
      within(replicas).getByRole("button", { name: "Remove from the preset" }),
    );
    await waitFor(() =>
      expect(last()?.body.zeebe).not.toHaveProperty("replicas"),
    );
  });

  it("shows the merge rule of each field that the draft sets in its group", () => {
    setup(fixtures.clusterPresets[0]);
    const rules = screen.getByRole("list", { name: "Merge rules of Brokers" });
    expect(rules.textContent).toContain("zeebe.replicas");
    expect(rules.textContent).toContain("A resource value replaces it");
  });

  it("edits the env lists in the scopes of the env editor, not as settings", () => {
    setup(fixtures.clusterPresets[0]);
    const settings = screen.getByRole("region", { name: "Brokers settings" });
    expect(
      within(settings).queryByRole("group", { name: "extraEnv" }),
    ).toBeNull();
    const scope = screen.getByRole("group", { name: "Brokers" });
    expect(
      within(scope)
        .getByRole("button", { name: /Brokers/ })
        .getAttribute("aria-expanded"),
    ).toBe("true");
    expect(within(scope).getByDisplayValue("JAVA_TOOL_OPTIONS")).toBeTruthy();
  });

  it("says where to change a variable of a scope that the editor cannot change", () => {
    const preset = fixtures.clusterPresets[0];
    setup(
      preset,
      {},
      {
        description: "",
        body: {
          ...preset.spec.cluster,
          extraEnv: [
            {
              name: "POD_IP",
              valueFrom: { fieldRef: { fieldPath: "status.podIP" } },
            },
          ],
        },
      },
    );
    expect(screen.getByRole("group", { name: "POD_IP" }).textContent).toContain(
      "Edit this variable with kubectl or through your Git repository",
    );
    expect(screen.queryByText(/YAML of the claim/)).toBeNull();
  });

  it("keeps the last valid env list and shows the YAML error again when the scope reopens", async () => {
    const { last, errors } = setup(fixtures.clusterPresets[0]);
    const brokers = screen.getByRole("group", { name: "Brokers" });
    const yaml = within(brokers).getByLabelText("extraEnvFrom of Brokers");
    const envFrom = () =>
      (last()?.body.zeebe as Record<string, unknown> | undefined)?.extraEnvFrom;
    const valid = [{ configMapRef: { name: "app" } }];
    fireEvent.change(yaml, {
      target: { value: "- configMapRef:\n    name: app\n" },
    });
    await waitFor(() => expect(envFrom()).toEqual(valid));
    fireEvent.change(yaml, { target: { value: "- configMapRef: [" } });
    await waitFor(() => expect(errors.mock.calls.at(-1)?.[0]).not.toEqual([]));
    const toggle = within(brokers).getByRole("button", { name: /Brokers/ });
    fireEvent.click(toggle);
    fireEvent.click(toggle);
    expect(
      (
        within(brokers).getByLabelText(
          "extraEnvFrom of Brokers",
        ) as HTMLTextAreaElement
      ).value,
    ).toBe("- configMapRef: [");
    expect(within(brokers).getByText(/Line 1/)).toBeTruthy();
    expect(envFrom()).toEqual(valid);
  });
});

describe("PresetEditor body", () => {
  const brokerReplicas = () =>
    within(screen.getByRole("region", { name: "Brokers settings" })).getByRole(
      "group",
      { name: "replicas" },
    );
  const medium = fixtures.clusterPresets[0];
  const cluster = medium.spec.cluster as Record<string, unknown> & {
    zeebe: Record<string, unknown>;
  };

  it("refuses a replicas value below the minimum of the CRD and keeps the last valid body", async () => {
    const { last, errors } = setup(medium);
    fireEvent.change(within(brokerReplicas()).getByRole("spinbutton"), {
      target: { value: "-1" },
    });
    expect(
      await within(brokerReplicas()).findByText("Enter 0 or more"),
    ).toBeTruthy();
    await waitFor(() =>
      expect(errors.mock.calls.at(-1)?.[0]).toEqual([
        "replicas: Enter 0 or more",
      ]),
    );
    expect(
      (last()?.body.zeebe as Record<string, unknown> | undefined)?.replicas ??
        3,
    ).toBe(3);
  });

  it("keeps a body field that the field schema does not know when another field changes", async () => {
    const { last } = setup(
      medium,
      {},
      { description: "", body: { ...cluster, futureField: "kept" } },
    );
    fireEvent.change(within(brokerReplicas()).getByRole("spinbutton"), {
      target: { value: "12" },
    });
    await waitFor(() =>
      expect(
        (last()?.body.zeebe as Record<string, unknown> | undefined)?.replicas,
      ).toBe(12),
    );
    expect(last()?.body.futureField).toBe("kept");
  });

  it("keeps an empty storage class, an empty block, and variables from a ConfigMap or the pod when another field changes", async () => {
    const body = {
      ...cluster,
      extraEnv: [
        {
          name: "NODE_NAME",
          valueFrom: { fieldRef: { fieldPath: "spec.nodeName" } },
        },
        {
          name: "APP_SETTINGS",
          valueFrom: { configMapKeyRef: { name: "app-settings", key: "yml" } },
        },
      ],
      zeebe: { ...cluster.zeebe, storageClassName: "", resources: {} },
    };
    const { last } = setup(medium, {}, { description: "", body });
    fireEvent.change(within(brokerReplicas()).getByRole("spinbutton"), {
      target: { value: "12" },
    });
    await waitFor(() =>
      expect(
        (last()?.body.zeebe as Record<string, unknown> | undefined)?.replicas,
      ).toBe(12),
    );
    expect(last()?.body).toEqual({
      ...body,
      zeebe: { ...body.zeebe, replicas: 12 },
    });
  });

  it("shows a Secret key that is missing in a user namespace", () => {
    setup(
      medium,
      {
        "team-a": [{ name: "db-credentials", keys: ["password"] }],
        "team-b": [{ name: "db-credentials", keys: ["user"] }],
      },
      {
        description: "",
        body: {
          auth: {
            clientSecretRef: { name: "db-credentials", key: "password" },
          },
        },
      },
    );
    expect(
      screen.getByText("db-credentials/password is missing in team-b."),
    ).toBeTruthy();
  });
});

describe("PresetEditor description", () => {
  it("edits the description", async () => {
    const { last } = setup(fixtures.clusterPresets[0]);
    fireEvent.change(screen.getByLabelText("Description"), {
      target: { value: "For the plane" },
    });
    await waitFor(() => expect(last()?.description).toBe("For the plane"));
  });

  it("names the lists that it cannot read in place of the Secret lists", () => {
    setup(fixtures.clusterPresets[0], {}, undefined, ["CamundaCluster"]);
    expect(screen.getByRole("alert").textContent).toBe(
      "The Secrets of the users are not known while the fleet manager cannot read CamundaCluster. Reload the page when it can read them.",
    );
  });
});
