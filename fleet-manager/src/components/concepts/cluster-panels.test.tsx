import { cleanup, render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, expect, it } from "vitest";
import { EndpointsPanel } from "./cluster-panels";
import { clusters } from "./fixtures";
import { configOf } from "./settings-data";

afterEach(cleanup);

it("keeps edited app and API addresses copyable without opening external sites", async () => {
  const user = userEvent.setup();
  const orders = clusters[0];
  const saved = configOf(orders);
  const config = {
    ...saved,
    plugins: saved.plugins!.map((plugin) =>
      plugin.section === "access"
        ? { ...plugin, parameters: { host: "custom.example.com" } }
        : plugin,
    ),
    attachments: {
      optimize: {
        managementAuthConfigRef: "keycloak",
        externalUrl: "https://reports.example.com",
      },
    },
  };
  render(<EndpointsPanel cluster={{ ...orders, config }} />);
  expect(screen.queryAllByRole("link")).toHaveLength(0);
  for (const [name, url] of [
    ["Operate", "https://custom.example.com/operate"],
    ["Optimize", "https://reports.example.com"],
    ["REST API", "https://custom.example.com/v2"],
  ]) {
    expect(screen.getByRole("button", { name: "Open " + name })).toHaveProperty(
      "disabled",
      true,
    );
    await user.click(
      screen.getByRole("button", { name: "Copy " + name + " address" }),
    );
    expect(await navigator.clipboard.readText()).toBe(url);
  }
});
