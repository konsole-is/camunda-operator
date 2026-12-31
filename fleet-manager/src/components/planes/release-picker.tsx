"use client";

import { useId } from "react";
import {
  NativeSelect,
  NativeSelectOption,
} from "@/components/ui/native-select";
import {
  type ManagementRelease,
  type Running,
  VERSION_LABEL,
  runningFields,
  selectedRelease,
  versionWarnings,
  versionsOf,
} from "@/lib/planes/versions";

export function ReleasePicker({
  value,
  allowed,
  releases,
  running,
  onChange,
}: {
  value?: string;
  allowed?: readonly string[];
  releases: readonly ManagementRelease[];
  running: Running;
  onChange: (name: string) => void;
}) {
  const id = useId();
  const release = selectedRelease(value, releases);
  const versions = versionsOf(release, running);
  const names = (allowed ?? [])
    .filter((name) => selectedRelease(name, releases))
    .sort();
  const stale = value && !names.includes(value);
  return (
    <section className="flex flex-col gap-3">
      <label htmlFor={id} className="font-heading text-base font-semibold">
        Management release
      </label>
      <NativeSelect
        id={id}
        value={value ?? ""}
        onChange={(event) => onChange(event.target.value)}
      >
        {!value && (
          <NativeSelectOption value="" disabled>
            Pick a management release
          </NativeSelectOption>
        )}
        {stale && (
          <NativeSelectOption value={value} disabled>
            {value} ({release ? "no longer allowed" : "missing"})
          </NativeSelectOption>
        )}
        {names.map((name) => (
          <NativeSelectOption key={name} value={name}>
            {name}
          </NativeSelectOption>
        ))}
      </NativeSelect>
      {names.length === 0 && (
        <p className="text-sm text-muted">
          The namespace environment offers no available management release.
        </p>
      )}
      {release && (
        <dl className="flex flex-col gap-1 text-sm">
          {runningFields(running).map((field) => (
            <div key={field} className="flex gap-4">
              <dt className="w-44 text-text-2">{VERSION_LABEL[field]}</dt>
              <dd className="font-mono">
                {versions[field] ?? "Missing version"}
              </dd>
            </div>
          ))}
        </dl>
      )}
      {versionWarnings(versions, running).map((warning) => (
        <p
          key={warning}
          role="note"
          className="rounded-md border border-warn/40 bg-warn/10 p-3 text-sm text-text"
        >
          {warning}
        </p>
      ))}
    </section>
  );
}
