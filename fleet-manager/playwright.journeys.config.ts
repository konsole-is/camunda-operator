import { defineConfig } from "@playwright/test";

const baseURL = process.env.FLEET_JOURNEYS_BASE_URL;
if (!baseURL) {
  throw new Error(
    "Set FLEET_JOURNEYS_BASE_URL to the address of the fleet manager",
  );
}

// The rules that lead the external address of an app with login, and the
// address of its provider, to a port-forward.
const hostRules = process.env.FLEET_JOURNEYS_HOST_RULES;

// The journeys run against the fleet manager on the kind harness, so this
// config starts no server. playwright.config.ts starts its webServer entries
// for every project, so the journeys cannot be a project of it.
export default defineConfig({
  testDir: "./e2e/journeys",
  outputDir: "./test-results",
  timeout: 120_000,
  workers: 1,
  forbidOnly: !!process.env.CI,
  reporter: [["list"]],
  // The pages follow the theme of the system. The journeys check dark only.
  // CI uploads outputDir when a journey fails.
  use: {
    browserName: "chromium",
    baseURL,
    colorScheme: "dark",
    trace: "retain-on-failure",
    screenshot: "only-on-failure",
  },
  // The two installs of the harness: the app without login on a port-forward,
  // and the app with login behind its Ingress. Run one project at a time.
  projects: [
    {
      name: "journeys",
      testMatch: "*.spec.ts",
      testIgnore: "login/**",
      teardown: "journeys-index",
    },
    {
      name: "login-journeys",
      testMatch: "login/*.spec.ts",
      teardown: "journeys-index",
      use: {
        ignoreHTTPSErrors: true,
        launchOptions: {
          args: hostRules ? [`--host-resolver-rules=${hostRules}`] : [],
        },
      },
    },
    { name: "journeys-index", testMatch: "index.teardown.ts" },
  ],
});
