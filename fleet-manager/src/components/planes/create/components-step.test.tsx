// @vitest-environment jsdom
import { cleanup, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it } from "vitest";
import type { CamundaManagementRelease } from "@/generated/crds/camundamanagementrelease";
import type { Environment } from "@/generated/crds/environment";
import { useCreateFlow } from "@/components/create/use-create-flow";
import { EMPTY_ADMIN } from "@/lib/planes/components";
import {
  EMPTY_PLANE_DRAFT,
  type PlaneContext,
  type PlaneDraft,
  componentsErrors,
} from "@/lib/planes/draft";
import { KEYCLOAK_REALM_WARNING } from "@/lib/planes/versions";
import { ComponentsStep } from "./components-step";

afterEach(cleanup);

const ctx: PlaneContext = {
  environments: [
    {
      metadata: { name: "production" },
      spec: {
        managementReleases: {
          allowed: ["standard", "next", "warning"],
          default: "standard",
        },
      },
    } as Environment,
  ],
  platformConfigs: [],
  takenNames: [],
  namespaces: [],
  releases: [
    {
      metadata: { name: "standard" },
      spec: {
        identity: { version: "8.9.10" },
        console: { version: "8.9.122" },
        webModeler: { version: "8.9.11" },
        keycloak: { version: "26.6.4" },
      },
    },
    {
      metadata: { name: "warning" },
      spec: {
        identity: { version: "8.9.10" },
        keycloak: { version: "26.7.0" },
      },
    },
    {
      metadata: { name: "next" },
      spec: {
        identity: { version: "8.10.7" },
        hub: { version: "8.10.9" },
        keycloak: { version: "26.6.4" },
      },
    },
    { metadata: { name: "other" }, spec: { identity: { version: "8.10.8" } } },
  ] as CamundaManagementRelease[],
  sections: [],
  registrations: [],
  accessRequests: [],
  authConfigs: [],
  planeClaims: [],
};

const keycloak: PlaneDraft = {
  ...EMPTY_PLANE_DRAFT,
  environment: "production",
  name: "plane-a",
  namespace: { kind: "existing", name: "platform" },
  mode: "keycloak",
  admin: { ...EMPTY_ADMIN, username: "admin" },
};

const SECRETS = [
  { name: "smtp", keys: ["username", "password"] },
  { name: "token-only", keys: ["password"] },
];

function Harness({
  initial,
  secrets = SECRETS,
}: {
  initial: PlaneDraft;
  secrets?: { name: string; keys: string[] }[];
}) {
  const flow = useCreateFlow<PlaneDraft>({
    steps: [{ id: "components", label: "Components and versions" }],
    initial,
  });
  return (
    <>
      <ComponentsStep
        draft={flow.draft}
        set={flow.set}
        ctx={ctx}
        secrets={secrets}
      />
      <output data-testid="draft">{JSON.stringify(flow.draft)}</output>
    </>
  );
}

const draftOf = () =>
  JSON.parse(screen.getByTestId("draft").textContent ?? "{}") as PlaneDraft;
const field = (label: string) =>
  screen.getByLabelText(label) as HTMLInputElement;

describe("ComponentsStep", () => {
  it("in OIDC mode asks for the claim name and value and no username", () => {
    render(<Harness initial={{ ...keycloak, mode: "oidc" }} />);
    expect(field("Claim name")).toBeTruthy();
    expect(field("Claim value")).toBeTruthy();
    expect(screen.queryByLabelText("Username")).toBeNull();
    expect(screen.queryByRole("group", { name: "Password Secret" })).toBeNull();
  });

  it("in Keycloak mode asks for the username, the email, and the password Secret", async () => {
    render(<Harness initial={{ ...keycloak, admin: EMPTY_ADMIN }} />);
    await userEvent.type(field("Username"), "root");
    await userEvent.type(field("Email"), "root@example.com");
    expect(screen.getByRole("group", { name: "Password Secret" })).toBeTruthy();
    expect(screen.getByText("Generated if empty.")).toBeTruthy();
    expect(draftOf().admin).toMatchObject({
      username: "root",
      email: "root@example.com",
    });
    expect(screen.queryByLabelText("Claim name")).toBeNull();
  });

  it("selects the default and shows supplied versions without editing them", async () => {
    render(<Harness initial={keycloak} />);
    expect(field("Management release").value).toBe("standard");
    expect(screen.queryByRole("option", { name: /other/ })).toBeNull();
    expect(screen.getByText("8.9.10")).toBeTruthy();
    expect(screen.queryByLabelText("Management Identity version")).toBeNull();
    expect(screen.queryByText("8.9.122")).toBeNull();
    await userEvent.click(field("Run Console"));
    expect(screen.getByText("8.9.122")).toBeTruthy();
  });

  it("keeps the existing apps until the user turns them off for Hub", async () => {
    render(
      <Harness initial={{ ...keycloak, console: true, webModeler: true }} />,
    );
    await userEvent.selectOptions(field("Management release"), "next");
    expect(draftOf()).toMatchObject({
      console: true,
      webModeler: true,
      hub: false,
    });
    expect(field("Run Hub").disabled).toBe(true);
    await userEvent.click(field("Run Console"));
    await userEvent.click(field("Run Web Modeler"));
    await userEvent.click(field("Run Hub"));
    expect(draftOf()).toMatchObject({
      console: false,
      webModeler: false,
      hub: true,
    });
  });
  it("offers Hub with SMTP for 8.10", async () => {
    render(<Harness initial={keycloak} />);
    await userEvent.selectOptions(field("Management release"), "next");
    expect(draftOf().releaseRef).toBe("next");
    expect(screen.queryByLabelText("Run Console")).toBeNull();
    expect(screen.queryByLabelText("Run Web Modeler")).toBeNull();
    await userEvent.click(field("Run Hub"));
    expect(field("SMTP port").value).toBe("587");
    expect(screen.getByText("8.10.9")).toBeTruthy();
    expect(componentsErrors(draftOf(), ctx).join(" ")).toMatch(
      /Hub needs the email/,
    );
  });

  it("warns about Keycloak 26.7 with Identity 8.9", async () => {
    render(<Harness initial={keycloak} />);
    await userEvent.selectOptions(field("Management release"), "warning");
    expect(screen.getByRole("note").textContent).toContain(
      KEYCLOAK_REALM_WARNING,
    );
    expect(componentsErrors(draftOf(), ctx)).toEqual([]);
  });

  it("shows the SMTP fields only while Web Modeler is on", async () => {
    render(<Harness initial={keycloak} />);
    expect(screen.queryByLabelText("SMTP host")).toBeNull();
    await userEvent.click(
      screen.getByRole("checkbox", { name: "Run Web Modeler" }),
    );
    expect(field("SMTP port").value).toBe("587");
    expect(
      (
        screen.getByRole("checkbox", { name: "STARTTLS" }) as HTMLElement
      ).getAttribute("aria-checked"),
    ).toBe("true");
    await userEvent.type(field("SMTP host"), "smtp.example.com");
    await userEvent.type(field("From address"), "modeler@example.com");
    await userEvent.selectOptions(
      screen.getByRole("combobox", { name: "Credentials Secret" }),
      "smtp",
    );
    expect(draftOf().mail).toMatchObject({
      smtpHost: "smtp.example.com",
      fromAddress: "modeler@example.com",
      credentialsSecret: "smtp",
    });
    expect(screen.getByText("8.9.11")).toBeTruthy();
    await userEvent.click(
      screen.getByRole("checkbox", { name: "Run Web Modeler" }),
    );
    expect(screen.queryByLabelText("SMTP host")).toBeNull();
  });

  it("offers only the Secrets that hold the keys username and password for SMTP", () => {
    render(<Harness initial={{ ...keycloak, webModeler: true }} />);
    const options = Array.from(
      (
        screen.getByRole("combobox", {
          name: "Credentials Secret",
        }) as HTMLSelectElement
      ).options,
    ).map((o) => o.value);
    expect(options).toEqual(["", "smtp"]);
  });

  it("keeps an SMTP Secret that the namespace does not hold until the admin picks another", () => {
    const mail = { ...keycloak.mail, credentialsSecret: "smtp" };
    render(
      <Harness
        initial={{ ...keycloak, webModeler: true, mail }}
        secrets={[{ name: "other", keys: ["username", "password"] }]}
      />,
    );
    expect(draftOf().mail.credentialsSecret).toBe("smtp");
    const select = screen.getByRole("combobox", {
      name: "Credentials Secret",
    }) as HTMLSelectElement;
    expect(select.value).toBe("smtp");
    expect(Array.from(select.options).map((o) => o.value)).toEqual([
      "",
      "smtp",
      "other",
    ]);
  });

  it("keeps an SMTP Secret that the namespace holds", () => {
    const mail = { ...keycloak.mail, credentialsSecret: "smtp" };
    render(<Harness initial={{ ...keycloak, webModeler: true, mail }} />);
    expect(draftOf().mail.credentialsSecret).toBe("smtp");
  });
});
