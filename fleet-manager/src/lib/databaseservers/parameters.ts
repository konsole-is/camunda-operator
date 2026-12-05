// This module runs in the browser and on the server.
import {
  DENIED_POSTGRES_PARAMETERS,
  MAX_POSTGRES_PARAMETERS,
  POSTGRES_PARAMETER_NAME_MESSAGE,
  POSTGRES_PARAMETER_NAME_PATTERN,
  POSTGRES_PARAMETER_VALUE_MESSAGE,
  RESERVED_POSTGRES_PARAMETER_PREFIX,
} from "@/generated/postgresparameters";

/** ParameterRow is one PostgreSQL parameter, by name. */
export type ParameterRow = { name: string; value: string };

const NAME = new RegExp(POSTGRES_PARAMETER_NAME_PATTERN);

/**
 * parameterRowError returns why the operator refuses row, with the rules of
 * the api module, or undefined for a row that it accepts. It names each
 * problem of the name and of the value.
 */
export function parameterRowError(row: ParameterRow): string | undefined {
  const problems: string[] = [];
  if (row.name === "") problems.push("Enter a parameter name.");
  else if (!NAME.test(row.name))
    problems.push(sentence(POSTGRES_PARAMETER_NAME_MESSAGE));
  else if (
    DENIED_POSTGRES_PARAMETERS.includes(row.name) ||
    row.name.startsWith(RESERVED_POSTGRES_PARAMETER_PREFIX)
  )
    problems.push(
      `Parameter ${row.name} belongs to the operator or the provider and cannot be set.`,
    );
  if (!validValue(row.value))
    problems.push(sentence(POSTGRES_PARAMETER_VALUE_MESSAGE));
  return problems.length > 0 ? problems.join(" ") : undefined;
}

/**
 * parametersError returns why the operator refuses rows as one map: more
 * than MAX_POSTGRES_PARAMETERS rows, or a name in two rows. It gives
 * undefined when the map can hold the rows.
 */
export function parametersError(
  rows: readonly ParameterRow[],
): string | undefined {
  if (rows.length > MAX_POSTGRES_PARAMETERS)
    return `A map holds at most ${MAX_POSTGRES_PARAMETERS} parameters. Remove ${rows.length - MAX_POSTGRES_PARAMETERS}.`;
  const seen = new Set<string>();
  for (const { name } of rows) {
    if (name !== "" && seen.has(name))
      return `The parameter ${name} is set twice.`;
    seen.add(name);
  }
  return undefined;
}

// validValue applies ValidPostgresParameterValue of the api module: no
// control character of ASCII and no backslash.
function validValue(value: string): boolean {
  return [...value].every((c) => {
    const code = c.charCodeAt(0);
    return code >= 0x20 && code !== 0x7f && c !== "\\";
  });
}

function sentence(rule: string): string {
  return `${rule[0].toUpperCase()}${rule.slice(1)}.`;
}
