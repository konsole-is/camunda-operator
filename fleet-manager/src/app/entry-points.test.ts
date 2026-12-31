// The proxy sees only the path of a request, and a client can send a server
// action to any path. So each page, server action, and route handler asks
// for its role itself. These tests read the source of all of them.
import { readdirSync, readFileSync } from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";
import ts from "typescript";
import { describe, expect, it } from "vitest";

const src = fileURLToPath(new URL("..", import.meta.url));

// The kubelet calls the health probe, and nobody has a session on the way to
// sign-in.
const OPEN = [/^app\/api\/healthz\/route\.ts$/, /^app\/auth\//];

const METHODS = ["GET", "HEAD", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"];

// Next.js renders a layout and an error page without the guard of a page, so
// what they import must not read the cluster. Look at a module before you add
// it here.
const UNGUARDED = [
  "@/components/auth/person-context",
  "@/components/fleet/app-shell",
  "@/components/fleet/git-banner",
  "@/components/fleet/git-pushes",
  "@/components/fleet/query-provider",
  "@/components/fleet/setup-breadcrumb",
  "@/components/fleet/setup-nav",
  "@/components/fleet/theme-switch",
  "@/lib/auth/access",
  "@/lib/theme",
];

type Guard = "requirePage" | "requireAction" | "requireRoute";

/** problemsOf gives each reason why the entry points of a file with the path file, under src/, are not guarded. */
function problemsOf(file: string, text: string): string[] {
  const source = ts.createSourceFile(
    file,
    text,
    ts.ScriptTarget.Latest,
    true,
    file.endsWith("x") ? ts.ScriptKind.TSX : ts.ScriptKind.TS,
  );
  const base = path.basename(file);
  const inApp = file.startsWith("app/");
  // The address of a page does not hold the names of its route groups.
  const address = file.replace(/\/\([^/)]*\)(?=\/)/g, "");
  const actions = isUseServer(source.statements[0]);
  const problems: string[] = [];

  const inline = (node: ts.Node) => {
    if (isUseServer(node) && !(actions && node === source.statements[0]))
      problems.push(`${file}: an action must be in a file of actions`);
    ts.forEachChild(node, inline);
  };
  inline(source);

  if (/^pages\//.test(file))
    return [
      ...problems,
      `${file}: this test does not know how to check this file`,
    ];
  if (
    inApp &&
    /^(layout|template|loading|error|global-error|not-found|default)\.[jt]sx?$/.test(
      base,
    )
  ) {
    for (const s of source.statements) {
      if (!ts.isImportDeclaration(s)) continue;
      const from = (s.moduleSpecifier as ts.StringLiteral).text;
      if (
        /^(@\/|\.)/.test(from) &&
        !from.endsWith(".css") &&
        !UNGUARDED.includes(from)
      )
        problems.push(`${file}: this file must not import ${from}`);
    }
    return problems;
  }

  let guard: Guard;
  if (actions) guard = "requireAction";
  else if (inApp && /^page\.(envtest\.)?[jt]sx?$/.test(base))
    guard = "requirePage";
  else if (inApp && /^route\.[jt]sx?$/.test(base)) guard = "requireRoute";
  else {
    if (
      inApp &&
      /^(sitemap|robots|manifest|icon|apple-icon|opengraph-image|twitter-image|default)\d*\.[jt]sx?$/.test(
        base,
      )
    )
      problems.push(`${file}: this test does not know how to check this file`);
    return problems;
  }
  if (actions && !inApp)
    return [...problems, `${file}: an action must be under app/`];
  if (OPEN.some((open) => open.test(file))) return problems;

  const role = address.startsWith("app/setup/") ? "admin" : "cluster-manager";
  if (
    !source.statements.some(
      (s) =>
        ts.isImportDeclaration(s) &&
        (s.moduleSpecifier as ts.StringLiteral).text === "@/lib/auth/access" &&
        s.importClause?.getText().includes(guard),
    )
  )
    problems.push(`${file}: ${guard} must come from @/lib/auth/access`);

  // The build has no login, so its local admin passes every guard. A page
  // that it renders ahead would then go out to everyone.
  if (
    !actions &&
    !source.statements.some(
      (s) => s.getText() === 'export const dynamic = "force-dynamic";',
    )
  )
    problems.push(`${file}: dynamic must be "force-dynamic"`);

  for (const statement of source.statements) {
    if (ts.isExportDeclaration(statement) || ts.isExportAssignment(statement)) {
      problems.push(`${file}: export each entry point where it is declared`);
      continue;
    }
    if (!isExported(statement) || isType(statement)) continue;
    if (ts.isVariableStatement(statement)) {
      for (const { name } of statement.declarationList.declarations)
        if (actions || !["dynamic", "metadata"].includes(name.getText()))
          problems.push(`${file}: ${name.getText()} must be a function`);
      continue;
    }
    const name = ts.isFunctionDeclaration(statement)
      ? (statement.name?.text ?? "default")
      : statement.getText().slice(0, 40);
    const known =
      ts.isFunctionDeclaration(statement) &&
      (guard === "requirePage"
        ? isDefault(statement)
        : guard === "requireAction" || METHODS.includes(name));
    if (!known) {
      problems.push(`${file}: this test does not know the export ${name}`);
      continue;
    }
    if (!startsWithGuard(statement.body?.statements ?? [], guard, role))
      problems.push(`${file}: ${name} must first ask for ${guard}("${role}")`);
  }
  return problems;
}

function isUseServer(node: ts.Node | undefined): boolean {
  return (
    node !== undefined &&
    ts.isExpressionStatement(node) &&
    ts.isStringLiteral(node.expression) &&
    node.expression.text === "use server"
  );
}

function modifiersOf(node: ts.Statement): ts.SyntaxKind[] {
  return ts.canHaveModifiers(node)
    ? (ts.getModifiers(node) ?? []).map((m) => m.kind)
    : [];
}
const isExported = (node: ts.Statement) =>
  modifiersOf(node).includes(ts.SyntaxKind.ExportKeyword);
const isDefault = (node: ts.Statement) =>
  modifiersOf(node).includes(ts.SyntaxKind.DefaultKeyword);
const isType = (node: ts.Statement) =>
  ts.isTypeAliasDeclaration(node) || ts.isInterfaceDeclaration(node);

function startsWithGuard(
  [first, second]: readonly ts.Statement[],
  guard: Guard,
  role: string,
): boolean {
  const call = `await ${guard}("${role}");`;
  const text = first?.getText();
  if (guard === "requireRoute")
    return (
      text === `const access = ${call}` &&
      second?.getText() === "if (access instanceof Response) return access;"
    );
  return text === call || text === `const person = ${call}`;
}

const files = readdirSync(src, { recursive: true, encoding: "utf8" })
  .map((file) => file.split(path.sep).join("/"))
  .filter((file) => /\.[jt]sx?$/.test(file) && !/\.test\.tsx?$/.test(file));

it("each page, server action, and route handler first asks for its role", () => {
  expect(
    files.flatMap((file) =>
      problemsOf(file, readFileSync(path.join(src, file), "utf8")),
    ),
  ).toEqual([]);
});

describe("the check of the entry points", () => {
  const imports = (guard: Guard) =>
    `import { ${guard} } from "@/lib/auth/access";\n` +
    (guard === "requireAction"
      ? ""
      : 'export const dynamic = "force-dynamic";\n');

  it.each([
    [
      "app/fleet/page.tsx",
      `${imports("requirePage")}export default async function Page() { await requirePage("cluster-manager"); return null; }`,
    ],
    [
      "app/setup/a/actions.ts",
      `"use server";\n${imports("requireAction")}
       export async function save() { const person = await requireAction("admin"); return person; }`,
    ],
    [
      "app/api/a/route.ts",
      `${imports("requireRoute")}export async function GET() {
         const access = await requireRoute("cluster-manager");
         if (access instanceof Response) return access;
         return new Response("ok");
       }`,
    ],
    [
      "app/(admin)/setup/a/page.tsx",
      `${imports("requirePage")}export default async function Page() { await requirePage("admin"); return null; }`,
    ],
    [
      "app/layout.tsx",
      `import { themeOf } from "@/lib/theme";\nimport "./globals.css";\nexport default function Layout() { return themeOf(); }`,
    ],
    ["app/api/healthz/route.ts", "export function GET() {}"],
    ["app/auth/sign-in/route.ts", "export async function GET() {}"],
    ["lib/text.ts", "export function text() {}"],
  ])("passes %s with its guard", (file, text) => {
    expect(problemsOf(file, text)).toEqual([]);
  });

  it.each([
    [
      "a page without a guard",
      "app/fleet/page.tsx",
      `${imports("requirePage")}export default async function Page() { return null; }`,
    ],
    [
      "a test page without a guard",
      "app/dev/a/page.envtest.tsx",
      `${imports("requirePage")}export default async function Page() { return null; }`,
    ],
    [
      "a guard that nobody awaits",
      "app/fleet/page.tsx",
      `${imports("requirePage")}export default async function Page() { requirePage("cluster-manager"); return null; }`,
    ],
    [
      "a Setup page that asks for the role cluster-manager",
      "app/setup/page.tsx",
      `${imports("requirePage")}export default async function Page() { await requirePage("cluster-manager"); return null; }`,
    ],
    [
      "a guard after another statement",
      "app/setup/a/actions.ts",
      `"use server";\n${imports("requireAction")}export async function save() { await write(); await requireAction("admin"); }`,
    ],
    [
      "one of two actions without a guard",
      "app/setup/a/actions.ts",
      `"use server";\n${imports("requireAction")}
       export async function a() { await requireAction("admin"); }
       export async function b() {}`,
    ],
    [
      "an action as a constant",
      "app/setup/a/actions.ts",
      `"use server";\n${imports("requireAction")}export const save = async () => {};`,
    ],
    [
      "an action that another module declares",
      "app/setup/a/actions.ts",
      `"use server";\n${imports("requireAction")}export { save } from "./save";`,
    ],
    [
      "an action inside a page",
      "app/fleet/page.tsx",
      `${imports("requirePage")}export default async function Page() {
         await requirePage("cluster-manager");
         async function save() { "use server"; }
         return save;
       }`,
    ],
    [
      "a file of actions outside app/",
      "lib/save.ts",
      `"use server";\nexport async function save() {}`,
    ],
    [
      "a route that ignores the refusal",
      "app/api/a/route.ts",
      `${imports("requireRoute")}export async function GET() { const access = await requireRoute("cluster-manager"); return new Response("ok"); }`,
    ],
    [
      "a second method without a guard",
      "app/api/a/route.ts",
      `${imports("requireRoute")}export async function GET() {
         const access = await requireRoute("cluster-manager");
         if (access instanceof Response) return access;
         return new Response("ok");
       }
       export async function POST() { return new Response("ok"); }`,
    ],
    [
      "metadata that a page reads before its guard",
      "app/fleet/page.tsx",
      `${imports("requirePage")}export async function generateMetadata() { return {}; }
       export default async function Page() { await requirePage("cluster-manager"); return null; }`,
    ],
    [
      "a guard of another module",
      "app/fleet/page.tsx",
      `import { requirePage } from "./mine";\nexport const dynamic = "force-dynamic";\nexport default async function Page() { await requirePage("cluster-manager"); return null; }`,
    ],
    [
      "a Setup page in a route group that asks for the role cluster-manager",
      "app/(admin)/setup/a/page.tsx",
      `${imports("requirePage")}export default async function Page() { await requirePage("cluster-manager"); return null; }`,
    ],
    [
      "a page that the build can render ahead",
      "app/fleet/page.tsx",
      `import { requirePage } from "@/lib/auth/access";\nexport default async function Page() { await requirePage("cluster-manager"); return null; }`,
    ],
    [
      "a page that the build renders ahead",
      "app/fleet/page.tsx",
      `import { requirePage } from "@/lib/auth/access";\nexport const dynamic = "force-static";\nexport default async function Page() { await requirePage("cluster-manager"); return null; }`,
    ],
    [
      "a route of the Pages Router",
      "pages/api/export.ts",
      "export default function handler() {}",
    ],
    [
      "an error page with a component that can read the cluster",
      "app/setup/not-found.tsx",
      `import { ClassListRoute } from "@/components/setup/server-classes/routes";\nexport default function NotFound() { return ClassListRoute; }`,
    ],
    [
      "a layout that reads the cluster",
      "app/fleet/layout.tsx",
      `import { list } from "@/lib/k8s/read";\nexport default async function Layout() { return list("Secret"); }`,
    ],
    [
      "a file that Next.js serves as a route of its own",
      "app/sitemap.ts",
      "export default function sitemap() { return []; }",
    ],
  ])("refuses %s", (_, file, text) => {
    const problems = problemsOf(file, text);
    expect(problems).toHaveLength(1);
    expect(problems[0]).toContain(file);
  });
});
