"use client";

import { Plus, X } from "lucide-react";
import { useId } from "react";
import { TextField } from "@/components/setup/form-parts";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import type { ValidationError } from "@/lib/schema";
import type { KeystoreEntry, SecureSettingsRow } from "./eck-settings-draft";

/**
 * SecureSettingsEditor edits the keystore Secrets of ECKSettings as rows of
 * a Secret name and its entries, each a key of the Secret and the keystore
 * entry that it becomes. One key can have more than one entry. The caller
 * keeps the rows: onChange gets every row after each edit. errors holds the
 * errors of the rows, with the path "<row>.secretName" or "<row>.entries",
 * counting rows from 0, and each shows under its row.
 */
export function SecureSettingsEditor({
  label,
  rows,
  errors,
  onChange,
}: {
  label: string;
  rows: readonly SecureSettingsRow[];
  errors: readonly ValidationError[];
  onChange: (rows: SecureSettingsRow[]) => void;
}) {
  const id = useId();
  const replace = (index: number, row: SecureSettingsRow) =>
    onChange(rows.map((r, i) => (i === index ? row : r)));
  const errorAt = (index: number, field: "secretName" | "entries") =>
    errors.find((e) => e.path === `${index}.${field}`)?.message;

  return (
    <fieldset className="flex min-w-0 flex-col gap-3">
      <legend className="mb-1 text-sm font-medium text-muted">{label}</legend>
      {rows.length === 0 && (
        <p className="text-sm text-muted">No keystore Secret.</p>
      )}
      {rows.map((row, index) => {
        const entriesError = errorAt(index, "entries");
        const hintId = `${id}-${index}-hint`;
        const errorId = `${id}-${index}-error`;
        const described = [hintId, entriesError && errorId]
          .filter(Boolean)
          .join(" ");
        const setEntries = (entries: KeystoreEntry[]) =>
          replace(index, { ...row, entries });
        return (
          // An index key is safe: the inputs are controlled, so a row keeps
          // its values when a row above it goes.
          <div
            key={index}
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
                  onClick={() => onChange(rows.filter((_, i) => i !== index))}
                >
                  <X />
                </Button>
              }
            />
            <fieldset className="flex min-w-0 flex-col gap-2">
              <legend className="mb-1 text-sm font-medium text-muted">
                Entries
              </legend>
              {row.entries.map((entry, at) => (
                <div
                  key={at}
                  role="group"
                  aria-label={`Entry ${at + 1}`}
                  className="flex items-center gap-2"
                >
                  <Input
                    aria-label="Key in the Secret"
                    className="font-mono"
                    spellCheck={false}
                    autoComplete="off"
                    value={entry.key}
                    aria-invalid={
                      entriesError && entry.key.trim() === "" ? true : undefined
                    }
                    aria-describedby={described}
                    onChange={(event) =>
                      setEntries(
                        row.entries.map((e, i) =>
                          i === at ? { ...e, key: event.target.value } : e,
                        ),
                      )
                    }
                  />
                  <Input
                    aria-label="Keystore entry"
                    placeholder="s3.client.default.access_key"
                    className="font-mono"
                    spellCheck={false}
                    autoComplete="off"
                    value={entry.path}
                    aria-invalid={
                      entriesError && entry.path.trim() === ""
                        ? true
                        : undefined
                    }
                    aria-describedby={described}
                    onChange={(event) =>
                      setEntries(
                        row.entries.map((e, i) =>
                          i === at ? { ...e, path: event.target.value } : e,
                        ),
                      )
                    }
                  />
                  <Button
                    variant="ghost"
                    size="icon-sm"
                    aria-label={`Remove entry ${at + 1}`}
                    onClick={() =>
                      setEntries(row.entries.filter((_, i) => i !== at))
                    }
                  >
                    <X />
                  </Button>
                </div>
              ))}
              <Button
                variant="outline"
                size="sm"
                className="self-start"
                onClick={() =>
                  setEntries([...row.entries, { key: "", path: "" }])
                }
              >
                <Plus aria-hidden />
                Add an entry
              </Button>
            </fieldset>
            <p id={hintId} className="text-xs text-muted">
              Without entries, ECK loads every key of the Secret under its own
              name.
            </p>
            {entriesError && (
              <p id={errorId} className="text-xs text-bad">
                {entriesError}
              </p>
            )}
          </div>
        );
      })}
      <Button
        variant="outline"
        size="sm"
        className="self-start"
        onClick={() => onChange([...rows, { secretName: "", entries: [] }])}
      >
        <Plus aria-hidden />
        Add a Secret
      </Button>
    </fieldset>
  );
}
