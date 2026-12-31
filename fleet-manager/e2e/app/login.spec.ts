// The login on the production build: the server is behind TLS, as behind an
// Ingress, and the provider is on another site (127.0.0.1, not localhost),
// so the browser applies the rules for cookies between sites.
import { type ChildProcess, spawn } from "node:child_process";
import { mkdtemp, readdir, readFile, rm, writeFile } from "node:fs/promises";
import net from "node:net";
import os from "node:os";
import path from "node:path";
import {
  type APIRequestContext,
  expect,
  type Page,
  type PlaywrightWorkerArgs,
  test as base,
} from "@playwright/test";
import { StubProvider } from "./stub-provider";
import {
  createCertificate,
  startTlsFront,
  startTlsServer,
  type TlsServer,
} from "./tls-front";

const CLIENT_SECRET = "stub-client-secret";
const SESSION_COOKIE = "__Host-fleet-session";

type LogLine = { event: string; [field: string]: unknown };

let dir: string;
let provider: StubProvider;
let servers: TlsServer[] = [];
let app: ChildProcess;
let output = "";
/** origin is the external address of the app. */
let origin: string;

const lines = (event: string): LogLine[] =>
  output
    .split("\n")
    .filter((line) => line.startsWith("{"))
    .map((line) => JSON.parse(line) as LogLine)
    .filter((line) => line.event === event);

base.beforeAll(async () => {
  dir = await mkdtemp(path.join(os.tmpdir(), "fleet-login-"));
  const certificate = createCertificate(dir);
  const port = await freePort();

  const issuerServer = await startTlsServer(certificate, (request) =>
    provider.handle(request),
  );
  const front = await startTlsFront(certificate, () => port);
  const api = await startTlsServer(certificate, emptyApiServer);
  servers = [issuerServer, front, api];
  origin = `https://localhost:${front.port}`;
  const issuer = `https://127.0.0.1:${issuerServer.port}`;
  provider = new StubProvider({
    issuer,
    clientId: "fleet-manager",
    clientSecret: CLIENT_SECRET,
    accounts: {
      ada: {
        idToken: {
          sub: "ada-id",
          name: "Ada Admin",
          email: "ada@example.com",
          groups: ["platform-admins"],
        },
      },
      carl: {
        idToken: {
          sub: "carl-id",
          name: "Carl Manager",
          email: "carl@example.com",
        },
        // This provider sends the groups only in UserInfo.
        userInfo: { groups: ["camunda-operators"] },
      },
      nina: {
        idToken: {
          sub: "nina-id",
          email: "nina@example.com",
          groups: ["staff"],
        },
      },
    },
  });

  // The app must not find the cluster of a developer.
  const kubeconfig = path.join(dir, "kubeconfig");
  await writeFile(
    kubeconfig,
    JSON.stringify({
      apiVersion: "v1",
      kind: "Config",
      clusters: [
        {
          name: "none",
          cluster: {
            server: `https://127.0.0.1:${api.port}`,
            "certificate-authority": certificate.file,
          },
        },
      ],
      users: [{ name: "none", user: {} }],
      contexts: [{ name: "none", context: { cluster: "none", user: "none" } }],
      "current-context": "none",
    }),
  );
  app = spawn(
    "./node_modules/.bin/next",
    ["start", "--hostname", "127.0.0.1", "--port", String(port)],
    {
      env: {
        ...process.env,
        FLEET_ENVTEST_BUILD: "0",
        NEXT_TELEMETRY_DISABLED: "1",
        NODE_EXTRA_CA_CERTS: certificate.file,
        KUBECONFIG: kubeconfig,
        FLEET_NAMESPACE: "camunda-operator-system",
        FLEET_EXTERNAL_URL: origin,
        FLEET_AUTH_ISSUER_URL: issuer,
        FLEET_AUTH_CLIENT_ID: "fleet-manager",
        FLEET_AUTH_CLIENT_SECRET: CLIENT_SECRET,
        FLEET_AUTH_ADMIN_GROUP: "platform-admins",
        FLEET_AUTH_CLUSTER_MANAGER_GROUP: "camunda-operators",
      },
      stdio: ["ignore", "pipe", "pipe"],
    },
  );
  for (const stream of [app.stdout!, app.stderr!])
    stream.on("data", (chunk) => (output += String(chunk)));
  await expect
    .poll(
      () =>
        fetch(`http://127.0.0.1:${port}/api/healthz`).then(
          (answer) => answer.status,
          () => `no answer: ${output}`,
        ),
      { timeout: 60_000 },
    )
    .toBe(200);
});

base.afterAll(async () => {
  if (app && app.exitCode === null) {
    const exit = new Promise((resolve) => app.once("exit", resolve));
    app.kill();
    await exit;
  }
  await Promise.all(servers.map((server) => server.close()));
  if (dir) await rm(dir, { recursive: true, force: true });
});

// Each test fails when a page that it opens breaks a rule of the
// Content-Security-Policy.
const test = base.extend({
  context: async ({ context }, provide) => {
    const violations: string[] = [];
    context.on("console", (message) => {
      if (message.text().includes("Content Security Policy"))
        violations.push(`${message.page()?.url()}: ${message.text()}`);
    });
    await provide(context);
    expect(violations).toEqual([]);
  },
});
test.use({ ignoreHTTPSErrors: true });

const atProvider = (page: Page) =>
  expect(page.getByRole("heading", { name: "Provider" })).toBeVisible();

/** signIn opens the path and signs the account in on the page of the provider. */
async function signIn(page: Page, account: string, path = "/fleet") {
  await page.goto(origin + path);
  await atProvider(page);
  await page.getByRole("link", { name: account }).click();
}

const sessionId = async (page: Page) =>
  (await page.context().cookies()).find((c) => c.name === SESSION_COOKIE)
    ?.value;

/** emptyApiServer answers as a Kubernetes API server that has empty ConfigMaps and no other object. */
async function emptyApiServer(request: Request): Promise<Response> {
  const [, namespace, name] =
    /\/namespaces\/([^/]+)\/configmaps\/([^/]+)$/.exec(
      new URL(request.url).pathname,
    ) ?? [];
  if (name === undefined)
    return Response.json(
      { apiVersion: "v1", kind: "Status", message: "not found", code: 404 },
      { status: 404 },
    );
  return Response.json({
    apiVersion: "v1",
    kind: "ConfigMap",
    metadata: { namespace, name, resourceVersion: "1" },
  });
}

/** endSession ends the session of page on the server. The browser keeps the cookie. */
async function endSession(
  page: Page,
  playwright: PlaywrightWorkerArgs["playwright"],
) {
  const cookie = `${SESSION_COOKIE}=${await sessionId(page)}`;
  const other = await playwright.request.newContext({
    ignoreHTTPSErrors: true,
  });
  await other.post(`${origin}/auth/sign-out`, {
    headers: { Cookie: cookie, Origin: origin },
    maxRedirects: 0,
  });
  await other.dispose();
}

/** actionId returns the id that the browser sends for the server action name of the file under src/app. */
async function actionId(file: string, name: string): Promise<string> {
  const { node } = JSON.parse(
    await readFile(".next/server/server-reference-manifest.json", "utf8"),
  ) as {
    node: Record<string, { filename: string; exportedName: string }>;
  };
  const found = Object.entries(node).find(
    ([, action]) =>
      action.filename.endsWith(`src/app/${file}`) &&
      action.exportedName === name,
  );
  expect(found, `${file} exports ${name}`).toBeTruthy();
  return found![0];
}

/** runAction sends the server action id to path, as the browser does. */
const runAction = (
  request: APIRequestContext,
  path: string,
  id: string,
  args: unknown[],
  headers: Record<string, string> = { Origin: origin },
) =>
  request.post(origin + path, {
    headers: {
      "Next-Action": id,
      "Content-Type": "text/plain;charset=UTF-8",
      Accept: "text/x-component",
      ...headers,
    },
    data: JSON.stringify(args),
    maxRedirects: 0,
  });

test("an admin signs in, and goes on to the page that they opened", async ({
  page,
}) => {
  await signIn(page, "ada", "/setup/releases?from=link");
  await expect(page).toHaveURL(`${origin}/setup/releases?from=link`);
  await expect(page.getByRole("navigation", { name: "Setup" })).toBeVisible();

  // Scripts run on the page, so the Content-Security-Policy lets them.
  await page.getByRole("button", { name: "Light" }).click();
  await expect(page.locator("html")).toHaveClass("light");

  const cookies = await page.context().cookies(origin);
  expect(cookies.find((c) => c.name === SESSION_COOKIE)).toMatchObject({
    domain: "localhost",
    path: "/",
    httpOnly: true,
    secure: true,
    sameSite: "Lax",
    expires: -1,
  });
  expect(cookies.map((c) => c.name)).not.toContain("__Host-fleet-sign-in");
  expect(lines("signed-in").at(-1)?.person).toEqual({
    id: "ada-id",
    name: "Ada Admin",
    email: "ada@example.com",
    role: "admin",
  });
});

test("a cluster manager gets Fleet and its actions, and nothing of Setup", async ({
  page,
}) => {
  await signIn(page, "carl");
  await expect(page).toHaveURL(`${origin}/fleet`);

  await page.goto(`${origin}/setup/settings`);
  await expect(page).toHaveURL(`${origin}/fleet/no-access`);
  await expect(
    page.getByRole("heading", { name: "Setup is for admins" }),
  ).toBeVisible();

  const create = await runAction(
    page.request,
    "/fleet/clusters/new",
    await actionId("fleet/clusters/new/actions.ts", "previewClusterCreate"),
    [{}],
  );
  expect(create.status()).toBe(200);
  expect(await create.text()).toContain('"errors"');

  // The client can send the action of a Setup page to any path.
  const save = await actionId("setup/settings/actions.ts", "saveSettings");
  for (const path of ["/fleet", "/setup/settings"]) {
    const before = lines("access-refused").length;
    const refused = await runAction(page.request, path, save, [{}, "1"]);
    // Next.js can answer a refused action with 200 and an error in the body.
    expect(await refused.text(), path).toMatch(/^\d+:E\{"digest"/m);
    await expect
      .poll(() => lines("access-refused").slice(before), path)
      .toMatchObject([
        { person: { id: "carl-id" }, needs: "admin", for: "action" },
      ]);
  }
});

test("an account in no group gets no session, and can use another account", async ({
  page,
}) => {
  await signIn(page, "nina", "/fleet/planes");
  await expect(page).toHaveURL(
    `${origin}/auth/no-access?return=%2Ffleet%2Fplanes`,
  );
  await expect(page.getByText("nina@example.com")).toBeVisible();
  expect(await sessionId(page)).toBeUndefined();
  expect(lines("sign-in-refused").at(-1)).toMatchObject({
    person: { id: "nina-id" },
    groups: ["staff"],
  });

  await page
    .getByRole("link", { name: "Sign in with another account" })
    .click();
  await atProvider(page);
  expect(new URL(page.url()).searchParams.get("prompt")).toBe("login");
  await page.getByRole("link", { name: "carl" }).click();
  await expect(page).toHaveURL(`${origin}/fleet/planes`);
});

test("nothing answers with data without a session", async ({ request }) => {
  const routes = (await readdir("src/app/api", { recursive: true }))
    .filter((file) => path.basename(file) === "route.ts")
    .map((file) => `/api/${path.dirname(file)}`);
  expect(routes).toContain("/api/watch");
  for (const route of routes) {
    const answer = await request.get(origin + route);
    expect(answer.status(), route).toBe(route === "/api/healthz" ? 200 : 401);
  }

  const id = await actionId(
    "fleet/clusters/new/actions.ts",
    "previewClusterCreate",
  );
  for (const path of ["/fleet/clusters/new", "/auth/signed-out"])
    expect((await runAction(request, path, id, [{}])).status(), path).toBe(401);

  // A Host header that somebody made up changes no redirect.
  const page = await request.get(`${origin}/fleet`, {
    maxRedirects: 0,
    headers: { Host: "evil.example", "X-Forwarded-Host": "evil.example" },
  });
  expect(page.status()).toBe(307);
  expect(page.headers().location).toBe(
    `${origin}/auth/sign-in?return=%2Ffleet`,
  );
});

test("a write from another site is refused, also with a session", async ({
  page,
}) => {
  await signIn(page, "ada");
  await expect(page).toHaveURL(`${origin}/fleet`);
  const id = await actionId(
    "fleet/clusters/new/actions.ts",
    "previewClusterCreate",
  );
  const origins: Record<string, string>[] = [
    {},
    { Origin: "https://evil.example" },
  ];
  for (const headers of origins) {
    const action = await runAction(
      page.request,
      "/fleet/clusters/new",
      id,
      [{}],
      headers,
    );
    expect(action.status()).toBe(403);
    const signOut = await page.request.post(`${origin}/auth/sign-out`, {
      headers,
      maxRedirects: 0,
    });
    expect(signOut.status()).toBe(403);
  }
  expect((await page.request.get(`${origin}/auth/session`)).status()).toBe(200);
});

test("a sign-out in one tab ends the live streams of another tab", async ({
  context,
  page,
}) => {
  await signIn(page, "ada");
  await expect(page).toHaveURL(`${origin}/fleet`);
  const other = await context.newPage();
  await other.goto(`${origin}/fleet`);
  await other.evaluate(async () => {
    const answer = await fetch("/api/watch?watch=kind%3DNope");
    const state = window as unknown as { stream: string };
    state.stream = `open ${answer.status}`;
    void answer.text().then(() => (state.stream = "ended"));
  });
  const stream = () =>
    other.evaluate(() => (window as unknown as { stream: string }).stream);
  await other.waitForTimeout(500);
  expect(await stream()).toBe("open 200");

  await page.evaluate(() => {
    const form = document.createElement("form");
    form.method = "POST";
    form.action = "/auth/sign-out";
    document.body.append(form);
    form.submit();
  });
  await expect(
    page.getByRole("heading", { name: "You are signed out" }),
  ).toBeVisible();
  await expect.poll(stream).toBe("ended");
  expect(await sessionId(page)).toBeUndefined();

  // The next page of the other tab needs a new sign-in.
  await other.getByRole("link", { name: "Setup" }).first().click();
  await atProvider(other);
});

test("a session that ended says so, and the person goes on where they were", async ({
  page,
  playwright,
}) => {
  await signIn(page, "ada");
  await expect(page).toHaveURL(`${origin}/fleet`);
  const ended = page.getByRole("heading", { name: "Your session ended" });

  await endSession(page, playwright);
  // The link does not load a new page: the router asks for its data.
  await page.getByRole("link", { name: "Setup" }).first().click();
  await expect(ended).toBeVisible();
  await page.getByRole("link", { name: "Sign in again" }).click();
  await atProvider(page);
  await page.getByRole("link", { name: "ada" }).click();
  await expect(page).toHaveURL(`${origin}/setup`);

  await endSession(page, playwright);
  await page.goto(`${origin}/fleet/planes`);
  await expect(ended).toBeVisible();
  await page.getByRole("link", { name: "Sign in again" }).click();
  await atProvider(page);
  await page.getByRole("link", { name: "ada" }).click();
  await expect(page).toHaveURL(`${origin}/fleet/planes`);
});

test("an edit stays on the page when the session ends, and the person goes on with it", async ({
  context,
  page,
  playwright,
}) => {
  await signIn(page, "ada", "/setup/new-preset");
  const name = page.getByRole("textbox", { name: "Name", exact: true });
  await name.fill("small-cluster");

  await endSession(page, playwright);
  const banner = page
    .getByRole("alert")
    .filter({ hasText: "Your changes are still on this page" });
  await expect(banner).toBeVisible();
  const opened = context.waitForEvent("page");
  await banner.getByRole("link", { name: "Open sign-in" }).click();
  const signInTab = await opened;
  await atProvider(signInTab);
  await signInTab.getByRole("link", { name: "ada" }).click();
  await expect(signInTab).toHaveURL(`${origin}/auth/signed-in`);
  await signInTab.close();

  // Playwright keeps each tab focused, so the return to the tab sends no event.
  await page.evaluate(() => window.dispatchEvent(new Event("focus")));
  await expect(banner).toBeHidden();
  await expect(page).toHaveURL(`${origin}/setup/new-preset`);
  await expect(name).toHaveValue("small-cluster");
});

test("of two tabs that sign in at the same time, the older one can try again", async ({
  context,
  page: older,
}) => {
  await older.goto(`${origin}/fleet`);
  await atProvider(older);
  const newer = await context.newPage();
  await newer.goto(`${origin}/fleet/planes`);
  await atProvider(newer);

  await older.getByRole("link", { name: "ada" }).click();
  await expect(older.getByText("The sign-in did not finish.")).toBeVisible();
  await expect(older).toHaveURL(`${origin}/auth/failed`);

  await newer.getByRole("link", { name: "ada" }).click();
  await expect(newer).toHaveURL(`${origin}/fleet/planes`);

  await older.getByRole("link", { name: "Try again" }).click();
  await atProvider(older);
  await older.getByRole("link", { name: "ada" }).click();
  await expect(older).toHaveURL(`${origin}/fleet`);
});

test("the log of the server holds no secret, code, or token", () => {
  expect(lines("signed-in").length).toBeGreaterThan(0);
  expect(provider.secrets.length).toBeGreaterThan(0);
  for (const secret of [CLIENT_SECRET, ...provider.secrets])
    expect(output).not.toContain(secret);
});

function freePort(): Promise<number> {
  return new Promise((resolve, reject) => {
    const probe = net.createServer();
    probe.once("error", reject);
    probe.listen(0, "127.0.0.1", () => {
      const { port } = probe.address() as net.AddressInfo;
      probe.close(() => resolve(port));
    });
  });
}
