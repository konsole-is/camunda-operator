import { ArrowRight, ChevronRight, KeyRound } from "lucide-react";
import { equalJSON, isObject } from "@/lib/policy";
import { cn } from "@/lib/utils";
import { fieldTitle, type Changes } from "./settings-data";

type Change = Changes[number];

function Reference({
  kind,
  source,
}: {
  kind: string;
  source: Record<string, unknown>;
}) {
  return (
    <span className="inline-flex max-w-full flex-wrap items-center gap-x-2 gap-y-1">
      {kind === "Secret" && (
        <KeyRound aria-hidden size={14} className="text-muted" />
      )}
      <span className="text-muted">{kind}</span>
      <code className="text-xs">{String(source.name)}</code>
      {source.key !== undefined && (
        <>
          <ChevronRight aria-hidden size={13} className="text-muted" />
          <span className="text-muted">Key</span>
          <code className="text-xs">{String(source.key)}</code>
        </>
      )}
      {source.optional === true && (
        <span className="text-xs text-muted">Optional</span>
      )}
    </span>
  );
}

const refs: Record<string, string> = {
  secretRef: "Secret",
  secretKeyRef: "Secret",
  configMapRef: "ConfigMap",
  configMapKeyRef: "ConfigMap",
};
function Value({ value, field }: { value: unknown; field: string }) {
  if (value === undefined || value === null)
    return <span className="text-muted">Unset</span>;
  if (typeof value === "boolean") return value ? "Yes" : "No";
  if (value === "") return <span className="text-muted">Empty string</span>;
  if (Array.isArray(value))
    return value.length ? (
      <ul className="grid gap-2">
        {value.map((item, i) => (
          <li className="border-l-2 border-current/25 pl-2" key={i}>
            <Value value={item} field={field} />
          </li>
        ))}
      </ul>
    ) : (
      "Empty list"
    );
  if (!isObject(value))
    return <span className="whitespace-pre-wrap">{String(value)}</span>;
  const kind = refs[field] ?? (/SecretRef$/.test(field) ? "Secret" : undefined);
  if (kind && typeof value.name === "string")
    return <Reference kind={kind} source={value} />;
  const entries = Object.entries(value);
  if (!entries.length) return "Empty map";
  return (
    <dl className="grid gap-1">
      {entries.map(([key, item]) => {
        const label =
          field.endsWith("Labels") || field.endsWith("Annotations")
            ? key
            : fieldTitle(key);
        return (
          <div key={key} className="flex flex-wrap items-baseline gap-x-2">
            <dt
              className={
                refs[key] || key === "valueFrom" ? "sr-only" : "text-muted"
              }
            >
              {label}
            </dt>
            <dd className="min-w-0">
              <Value value={item} field={key} />
            </dd>
          </div>
        );
      })}
    </dl>
  );
}

function entriesOf(value: unknown, field: string) {
  if (value === undefined) return new Map<string, unknown>();
  if (field === "extraEnv" && Array.isArray(value)) {
    const entries = new Map<string, unknown>();
    for (const variable of value) {
      if (
        !isObject(variable) ||
        typeof variable.name !== "string" ||
        entries.has(variable.name)
      )
        return;
      entries.set(variable.name, variable.valueFrom ?? variable.value ?? "");
    }
    return entries;
  }
  if ((field === "podLabels" || field === "podAnnotations") && isObject(value))
    return new Map(Object.entries(value));
}

function namedChanges(change: Change, field: string) {
  const before = entriesOf(change.before.value, field);
  const after = entriesOf(change.after.value, field);
  if (!before || !after) return [];
  const names = new Set([...after.keys(), ...before.keys()]);
  return [...names]
    .filter((name) => !equalJSON(before.get(name), after.get(name)))
    .map((name) => ({
      name,
      before: before.get(name),
      after: after.get(name),
      action: !before.has(name)
        ? "Added"
        : !after.has(name)
          ? "Removed"
          : "Changed",
    }));
}

function Side({
  value,
  preset,
  field,
  proposed = false,
}: {
  field: string;
  value: unknown;
  preset?: boolean;
  proposed?: boolean;
}) {
  return (
    <div
      className={cn(
        "min-w-0 wrap-anywhere",
        proposed ? "font-medium text-ok" : "text-muted",
      )}
    >
      <span className="sr-only">{proposed ? "Proposed " : "Current "}</span>
      <Value value={value} field={field} />
      {preset && (
        <span className="ml-1.5 text-xs font-normal text-muted">
          From preset
        </span>
      )}
    </div>
  );
}

export function ReviewChange({ change }: { change: Change }) {
  const field = change.key.split(".").at(-1)!;
  const entries = namedChanges(change, field);
  return (
    <div className="grid items-center gap-3 border-t border-divider px-5 py-4 @min-[760px]/content:grid-cols-[minmax(0,1fr)_minmax(0,2fr)]">
      <h3 title={"spec." + change.key} className="font-medium wrap-anywhere">
        {change.label}
      </h3>
      {entries.length > 0 ? (
        <ul className="min-w-0 divide-y divide-divider text-[13px]">
          {entries.map(({ name, before, after, action }) => (
            <li
              key={name}
              className="grid min-w-0 items-center gap-2 py-3 first:pt-0 last:pb-0 @min-[560px]/content:grid-cols-2 @min-[560px]/content:gap-x-[39px]"
            >
              <div className="flex min-w-0 flex-wrap items-center gap-2">
                <span
                  className={cn(
                    "rounded-md px-2 py-1 text-xs font-medium",
                    action === "Added"
                      ? "bg-ok/10 text-ok"
                      : action === "Removed"
                        ? "bg-bad/10 text-bad"
                        : "bg-info/10 text-info",
                  )}
                >
                  {action}
                </span>
                <code className="text-xs wrap-anywhere text-text">{name}</code>
              </div>
              <div className="flex min-w-0 flex-wrap items-center gap-x-3 gap-y-1 wrap-anywhere">
                {action === "Changed" && (
                  <>
                    <Side field={field} value={before} />
                    <ArrowRight aria-hidden size={14} className="text-muted" />
                  </>
                )}
                <div
                  className={action === "Removed" ? "text-bad" : "text-text-2"}
                >
                  <Value
                    value={action === "Removed" ? before : after}
                    field={field}
                  />
                </div>
              </div>
            </li>
          ))}
        </ul>
      ) : (
        <div className="grid grid-cols-[1fr_auto_1fr] items-center gap-3 text-[13px]">
          <Side {...change.before} field={field} />
          <ArrowRight aria-hidden size={15} className="text-muted" />
          <Side {...change.after} field={field} proposed />
        </div>
      )}
    </div>
  );
}
