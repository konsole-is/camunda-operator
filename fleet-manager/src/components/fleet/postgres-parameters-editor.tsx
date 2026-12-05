"use client";

import { Plus, X } from "lucide-react";
import { useId } from "react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";
import {
  type ParameterRow,
  parameterRowError,
  parametersError,
} from "@/lib/databaseservers/parameters";

/**
 * PostgresParametersEditor edits PostgreSQL parameters as rows of name and
 * value. It shows the error of parameterRowError under each row and the
 * error of parametersError under the rows, with the rules of the api
 * module, and does not hold a row back: onChange gets every row after each
 * edit, also a row with an error. The caller keeps the rows.
 */
export function PostgresParametersEditor({
  label = "PostgreSQL parameters",
  rows,
  onChange,
}: {
  label?: string;
  rows: readonly ParameterRow[];
  onChange: (rows: ParameterRow[]) => void;
}) {
  const id = useId();
  const mapError = parametersError(rows);
  const replace = (index: number, row: ParameterRow) =>
    onChange(rows.map((r, i) => (i === index ? row : r)));

  return (
    <fieldset className="flex min-w-0 flex-col gap-2">
      <legend className="mb-1 text-sm font-medium text-muted">{label}</legend>
      {rows.length === 0 && (
        <p className="text-sm text-muted">No parameters.</p>
      )}
      {rows.map((row, index) => {
        const error = parameterRowError(row);
        const errorId = `${id}-${index}-error`;
        const described = error ? errorId : undefined;
        return (
          // An index key is safe: the inputs are controlled, so a row keeps
          // its values when a row above it goes.
          <div
            key={index}
            role="group"
            aria-label={`Parameter ${index + 1}`}
            className="flex flex-col gap-1"
          >
            <div className="flex items-center gap-2">
              <Input
                aria-label="Name"
                placeholder="work_mem"
                className="font-mono"
                spellCheck={false}
                autoComplete="off"
                value={row.name}
                aria-invalid={error ? true : undefined}
                aria-describedby={described}
                onChange={(event) =>
                  replace(index, { ...row, name: event.target.value })
                }
              />
              {/* A text input turns a pasted line break into a space, and
                  the value rule never sees it. A textarea keeps it. */}
              <Textarea
                aria-label="Value"
                placeholder="16MB"
                rows={1}
                className="h-8 min-h-8 resize-none py-1 font-mono"
                spellCheck={false}
                autoComplete="off"
                value={row.value}
                aria-invalid={error ? true : undefined}
                aria-describedby={described}
                onChange={(event) =>
                  replace(index, { ...row, value: event.target.value })
                }
              />
              <Button
                variant="ghost"
                size="icon-sm"
                aria-label={`Remove parameter ${index + 1}`}
                onClick={() => onChange(rows.filter((_, i) => i !== index))}
              >
                <X />
              </Button>
            </div>
            {error && (
              <p id={errorId} className="text-xs text-bad">
                {error}
              </p>
            )}
          </div>
        );
      })}
      {mapError && (
        <p role="alert" className="text-xs text-bad">
          {mapError}
        </p>
      )}
      <Button
        variant="outline"
        size="sm"
        className="self-start"
        onClick={() => onChange([...rows, { name: "", value: "" }])}
      >
        <Plus aria-hidden />
        Add a parameter
      </Button>
    </fieldset>
  );
}
