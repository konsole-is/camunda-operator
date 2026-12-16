"use client";

import { Plus, X } from "lucide-react";
import { useRef, useState } from "react";
import { KeyValueEditor } from "@/components/fleet/key-value-editor";
import { TextField } from "@/components/setup/form-parts";
import { Button } from "@/components/ui/button";
import type { ValidationError } from "@/lib/schema";
import type { SecureSettingsRow } from "./eck-settings-draft";

/**
 * SecureSettingsEditor edits the keystore Secrets of ECKSettings as rows of
 * a Secret name and a map from a key of the Secret to its keystore entry.
 * The caller keeps the rows: onChange gets every row after each edit. errors
 * holds the errors of the rows, with the path "<row>.secretName" or
 * "<row>.entries", counting rows from 0, and each shows under its row.
 * onErrors gets the errors of the entry editors.
 */
export function SecureSettingsEditor({
  label,
  rows,
  errors,
  onChange,
  onErrors,
}: {
  label: string;
  rows: readonly SecureSettingsRow[];
  errors: readonly ValidationError[];
  onChange: (rows: SecureSettingsRow[]) => void;
  onErrors?: (errors: ValidationError[]) => void;
}) {
  // The entry editor of a row keeps its own rows, so each row keeps its key
  // when a row above it goes away. Rows change only through this editor.
  const [ids, setIds] = useState(() => rows.map((_, i) => i));
  const entryErrors = useRef<Record<number, ValidationError[]>>({});

  const replace = (index: number, row: SecureSettingsRow) =>
    onChange(rows.map((r, i) => (i === index ? row : r)));
  const add = () => {
    setIds([...ids, Math.max(-1, ...ids) + 1]);
    onChange([...rows, { secretName: "" }]);
  };
  const remove = (index: number) => {
    delete entryErrors.current[ids[index]];
    setIds(ids.filter((_, i) => i !== index));
    onErrors?.(Object.values(entryErrors.current).flat());
    onChange(rows.filter((_, i) => i !== index));
  };
  const errorAt = (index: number, field: "secretName" | "entries") =>
    errors.find((e) => e.path === `${index}.${field}`)?.message;

  return (
    <fieldset className="flex min-w-0 flex-col gap-3">
      <legend className="mb-1 text-sm font-medium text-muted">{label}</legend>
      {rows.length === 0 && (
        <p className="text-sm text-muted">No keystore Secret.</p>
      )}
      {rows.map((row, index) => {
        const id = ids[index] ?? -1 - index;
        const entriesError = errorAt(index, "entries");
        return (
          <div
            key={id}
            role="group"
            aria-label={`Secret ${index + 1}`}
            className="flex flex-col gap-2 rounded-md border border-border p-3"
          >
            <TextField
              label="Name of the Secret"
              value={row.secretName}
              mono
              error={errorAt(index, "secretName")}
              onChange={(secretName) => replace(index, { ...row, secretName })}
              after={
                <Button
                  variant="ghost"
                  size="icon-sm"
                  aria-label={`Remove Secret ${index + 1}`}
                  onClick={() => remove(index)}
                >
                  <X />
                </Button>
              }
            />
            <KeyValueEditor
              label="Entries"
              keyLabel="Key in the Secret"
              valueLabel="Keystore entry"
              defaultValue={row.entries}
              onChange={(entries) =>
                replace(index, {
                  secretName: row.secretName,
                  ...(entries && { entries }),
                })
              }
              onErrors={(found) => {
                entryErrors.current[id] = found;
                onErrors?.(Object.values(entryErrors.current).flat());
              }}
            />
            {entriesError && <p className="text-xs text-bad">{entriesError}</p>}
            <p className="text-xs text-muted">
              Without entries, ECK loads every key of the Secret under its own
              name.
            </p>
          </div>
        );
      })}
      <Button variant="outline" size="sm" className="self-start" onClick={add}>
        <Plus aria-hidden />
        Add a Secret
      </Button>
    </fieldset>
  );
}
