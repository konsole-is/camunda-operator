"use client";

import {
  Fragment,
  type ReactNode,
  useEffect,
  useId,
  useRef,
  useState,
} from "react";
import { Badge } from "@/components/ui/badge";
import type {
  EditableParameter,
  OptionView,
  ParameterRule,
  PluginSelection,
  SectionView,
} from "@/lib/policy/types";
import { givesNoValue, valueProblem } from "@/lib/drafts";
import { type ValidationError, schemaRules } from "@/lib/schema";
import { overridesProblems } from "@/lib/databaseservers/check";
import { withOffer } from "@/lib/databaseservers/size";
import { cn } from "@/lib/utils";
import { ParameterField, RuleHints } from "./parameter-field";
import { ServerSizeFields } from "./server-size-fields";
import { Radio } from "@/components/ui/radio";
import { Checkbox } from "@/components/ui/checkbox";

/** Values holds the parameter values that the form edits, by registration and parameter. */
type Values = Record<string, Record<string, unknown>>;

/** ParseErrors holds the errors of YAML that does not parse, by registration and parameter. */
type ParseErrors = Record<string, Record<string, ValidationError[]>>;

/** FieldError is an error of the form, with the key of its parameter. An error of the section has no key. */
type FieldError = { key?: string; error: ValidationError };

/**
 * parameterKey names one parameter of one registration in the touched set,
 * the generations, and the errors. A Kubernetes object name cannot hold "/",
 * so a registration whose name starts with another name never shares a key
 * with it. The merge FieldPath and the schema error path have other roots
 * and stay other grammars on purpose.
 */
function parameterKey(registration: string, parameter: string): string {
  return `${registration}/${parameter}`;
}

/**
 * SectionCards is one section of a create flow: a card for each allowed
 * option, the Default label on the option that the environment preselects,
 * and, under each selected option, its parameters. A claim-editable parameter
 * is a field that is checked against its schema, or, with an allowed list, a
 * select or a checkbox group for an array that shows the labels and submits
 * the names. An array whose choices are whole lists is a select of one name.
 * The size values of a built-in server (OptionView.serverSize) get
 * ServerSizeFields, with the size offers of the class that the option picks,
 * in place of the rows of the values that they cover. A change of the
 * class removes the size of the size values, so the size of the
 * environment applies until the person picks a size for the new class. The
 * form checks the size values by the rules of the operator.
 * An allowed list preselects the choices whose values the environment value
 * holds. A selection holds each allowed list that the claim or the person
 * set, and each other parameter that differs from the policy. A parameter
 * that givesNoValue names stays out of it, so the policy value applies,
 * and a required one is an error only when the policy gives no value. The
 * form does not check an allowed list that the claim and the
 * person did not set and that the policy gives a value, because the policy
 * value applies as it is. Each x-kubernetes-validations rule of a
 * claim-editable parameter shows as a hint under it, and each rule of the
 * root of an option's schema shows under the option when the option has a
 * claim-editable parameter. The form does not check the rules. A selected
 * option that new options no longer hold, or disable, leaves the selection.
 * onChange gets the initial selections and errors once, then each change.
 * An error path is `<registration>/<parameter>`, then `.<path>` for an error
 * inside the value, or the section name when a required section has no
 * selection.
 */
export function SectionCards({
  section,
  defaultValue,
  onChange,
}: {
  section: SectionView;
  defaultValue?: PluginSelection[];
  onChange?: (selections: PluginSelection[], errors: ValidationError[]) => void;
}) {
  const id = useId();
  const [selected, setSelected] = useState<string[]>(() =>
    initialSelection(section, defaultValue),
  );
  const [values, setValues] = useState<Values>(() =>
    initialValues(section, defaultValue),
  );
  // A parameter that the claim or the user set. The others follow the policy.
  const [touched, setTouched] = useState<ReadonlySet<string>>(
    () =>
      new Set(
        (defaultValue ?? []).flatMap((s) =>
          Object.keys(s.parameters ?? {}).map((name) =>
            parameterKey(s.registration, name),
          ),
        ),
      ),
  );
  const [parseErrors, setParseErrors] = useState<ParseErrors>({});
  const [seenSection, setSeenSection] = useState(section);
  // A YAML field keeps its own text, so a new default needs a new field.
  const [generations, setGenerations] = useState<Record<string, number>>({});

  if (section !== seenSection) {
    setSeenSection(section);
    const kept = selected.filter((r) => {
      const option = findOption(section, r);
      return !!option && !option.disabledReason;
    });
    setSelected(kept);
    setParseErrors(errorsOf(parseErrors, kept));
    setValues(withPolicy(section, values, touched));
    setGenerations(nextGenerations(section, generations, touched));
  }

  const selections = selectionsOf(section, selected, values, touched);
  const fieldErrors = sectionErrors(
    section,
    selected,
    values,
    parseErrors,
    touched,
  );
  const errors = fieldErrors.map((f) => f.error);
  const report = JSON.stringify([selections, errors]);
  const reported = useRef<string | undefined>(undefined);
  useEffect(() => {
    if (reported.current === report) return;
    reported.current = report;
    onChange?.(selections, errors);
  });

  // An option that leaves the selection loses its YAML drafts, so their
  // errors go too.
  const pick = (next: string[]) => {
    setSelected(next);
    setParseErrors(errorsOf(parseErrors, next));
  };
  const setParameter = (
    registration: string,
    name: string,
    value: unknown,
    parse: ValidationError[] = [],
  ) => {
    const changed: Record<string, unknown> = { [name]: value };
    const serverSize = findOption(section, registration)?.serverSize;
    const current = values[registration] ?? {};
    // A size of one class is no choice of another class.
    if (
      serverSize &&
      name === serverSize.classParameter &&
      !same(value, current[name])
    )
      changed[serverSize.parameter] = withOffer(
        current[serverSize.parameter],
        undefined,
      );
    setValues({
      ...values,
      [registration]: { ...current, ...changed },
    });
    setParseErrors({
      ...parseErrors,
      [registration]: { ...parseErrors[registration], [name]: parse },
    });
    const nextTouched = new Set(touched);
    for (const key of Object.keys(changed))
      nextTouched.add(parameterKey(registration, key));
    setTouched(nextTouched);
  };

  const many = section.selection === "Many";
  const showEmpty = !many && !section.required && !!section.emptyOptionLabel;

  return (
    <fieldset className="flex min-w-0 flex-col gap-3">
      <legend className="mb-1 flex items-center gap-2 font-heading text-base font-semibold text-text">
        {section.label}
        {section.required && <Badge variant="outline">Required</Badge>}
      </legend>
      {section.description && (
        <p className="-mt-1 text-sm text-muted">{section.description}</p>
      )}
      <div className="grid gap-3 md:grid-cols-2 @5xl:grid-cols-3">
        {showEmpty && (
          <OptionCard
            name={`${id}-option`}
            type="radio"
            checked={selected.length === 0}
            label={section.emptyOptionLabel!}
            onPick={() => pick([])}
          />
        )}
        {section.options.map((option, index) => {
          const isSelected = selected.includes(option.registration);
          return (
            <OptionCard
              key={option.registration}
              name={`${id}-option`}
              type={many ? "checkbox" : "radio"}
              checked={isSelected}
              label={option.label}
              description={option.description}
              isDefault={option.isDefault}
              disabledReason={option.disabledReason}
              onPick={(on) =>
                pick(
                  many
                    ? on
                      ? [...selected, option.registration]
                      : selected.filter((r) => r !== option.registration)
                    : [option.registration],
                )
              }
            >
              {isSelected && (
                <OptionParameters
                  idPrefix={`${id}-${index}`}
                  option={option}
                  values={values[option.registration] ?? {}}
                  generations={generations}
                  errors={fieldErrors.filter(
                    (f) => f.key !== undefined && touched.has(f.key),
                  )}
                  onValue={(name, value, parse) =>
                    setParameter(option.registration, name, value, parse)
                  }
                />
              )}
            </OptionCard>
          );
        })}
      </div>
    </fieldset>
  );
}

/**
 * OptionCard is one option. The parameters (children) sit inside the card
 * but outside its label, so a click in a field does not toggle the option.
 */
function OptionCard({
  name,
  type,
  checked,
  label,
  description,
  isDefault = false,
  disabledReason,
  onPick,
  children,
}: {
  name: string;
  type: "radio" | "checkbox";
  checked: boolean;
  label: string;
  description?: string;
  isDefault?: boolean;
  disabledReason?: string;
  onPick: (on: boolean) => void;
  children?: ReactNode;
}) {
  return (
    <div
      className={cn(
        "flex min-w-0 flex-col gap-3 rounded-md border bg-panel p-3",
        checked ? "border-accent" : "border-border",
      )}
    >
      <label
        className={cn(
          "flex min-h-6 gap-3",
          disabledReason ? "cursor-not-allowed" : "cursor-pointer",
        )}
      >
        {type === "radio" ? (
          <Radio
            name={name}
            checked={checked}
            disabled={!!disabledReason}
            onChange={(event) => onPick(event.target.checked)}
            className="mt-1"
          />
        ) : (
          <Checkbox
            name={name}
            checked={checked}
            disabled={!!disabledReason}
            onCheckedChange={(on) => onPick(on === true)}
            className="mt-1"
          />
        )}
        <span className="flex min-w-0 flex-col gap-0.5">
          <span
            className={cn(
              "flex flex-wrap items-center gap-2 text-sm font-medium",
              disabledReason ? "text-muted" : "text-text",
            )}
          >
            {label}
            {isDefault && <Badge variant="secondary">Default</Badge>}
          </span>
          {description && (
            <span className="text-sm text-muted">{description}</span>
          )}
          {disabledReason && (
            <span className="text-sm text-warn">{disabledReason}</span>
          )}
        </span>
      </label>
      {children}
    </div>
  );
}

/** OptionParameters shows the choice cards of an option, then its other parameters. */
function OptionParameters({
  idPrefix,
  option,
  values,
  generations,
  errors,
  onValue,
}: {
  idPrefix: string;
  option: OptionView;
  values: Record<string, unknown>;
  generations: Record<string, number>;
  errors: FieldError[];
  onValue: (name: string, value: unknown, parse?: ValidationError[]) => void;
}) {
  const choiceRule =
    option.choices &&
    option.parameters.find((r) => r.name === option.choices!.parameter);
  // A locked pick shows as a locked field, because it has no value to mark.
  const choices =
    choiceRule?.claimEditable === false ? undefined : option.choices;
  const errorOf = (name: string) =>
    errors.find((f) => f.key === parameterKey(option.registration, name))?.error
      .message;
  const serverSize = option.serverSize;
  const sized =
    serverSize !== undefined &&
    option.parameters.some(
      (r) => r.name === serverSize.parameter && r.claimEditable,
    );
  // The built-in takes a value of the overrides over the value of the same
  // name, so the size inputs replace the row of that name.
  const rest = option.parameters.filter(
    (r) =>
      r.name !== choices?.parameter &&
      !(sized && serverSize.covers.includes(r.name)),
  );
  const sizeEnvironment = sized
    ? {
        ...serverSize.environment,
        ...Object.fromEntries(
          serverSize.covers
            .filter(
              (name) =>
                option.parameters.find((r) => r.name === name)?.claimEditable &&
                values[name] !== undefined,
            )
            .map((name) => [name, values[name]]),
        ),
      }
    : undefined;
  const fieldErrorsOf = (name: string) => {
    const key = parameterKey(option.registration, name);
    return Object.fromEntries(
      errors
        .filter((f) => f.key === key && f.error.path.startsWith(`${key}.`))
        .map((f) => [f.error.path.slice(key.length + 1), f.error.message]),
    );
  };
  const choiceError = choices && errorOf(choices.parameter);
  const choiceRules =
    choices && choiceRule?.claimEditable
      ? schemaRules(choiceRule.schema ?? {})
      : [];
  const optionRules = option.parameters.some((r) => r.claimEditable)
    ? schemaRules(option.schema ?? {}).filter((r) => r.path === "")
    : [];
  if (!choices && rest.length === 0 && optionRules.length === 0) return null;
  return (
    <div className="flex flex-col gap-3 border-t border-divider pt-3">
      {choices && (
        <fieldset
          aria-describedby={
            [
              choiceError && `${idPrefix}-choice-error`,
              choiceRules.length > 0 && `${idPrefix}-choice-rules`,
            ]
              .filter(Boolean)
              .join(" ") || undefined
          }
          className="flex flex-col gap-2"
        >
          <legend className="mb-1 text-sm font-medium text-muted">
            {choiceRule?.label ?? "Preset"}
          </legend>
          <div className="grid gap-2 sm:grid-cols-[repeat(auto-fill,minmax(18rem,1fr))]">
            {choices.items.map((item) => {
              const current = values[choices.parameter];
              return (
                <label
                  key={item.name}
                  className={cn(
                    "flex min-w-0 gap-2 rounded-md border p-2 text-sm",
                    current === item.name ? "border-accent" : "border-border",
                  )}
                >
                  <Radio
                    name={`${idPrefix}-choice`}
                    checked={current === item.name}
                    onChange={() => onValue(choices.parameter, item.name)}
                    className="mt-0.5"
                  />
                  <span className="flex min-w-0 flex-col gap-1">
                    <span className="break-words font-medium text-text">
                      {item.name}
                    </span>
                    {item.specs && item.specs.length > 0 && (
                      <dl className="grid grid-cols-[auto_minmax(0,1fr)] gap-x-3 text-xs">
                        {item.specs.map((spec) => (
                          <Fragment key={spec.label}>
                            <dt className="text-muted">{spec.label}</dt>
                            <dd className="break-words text-text-2">
                              {spec.value}
                            </dd>
                          </Fragment>
                        ))}
                      </dl>
                    )}
                  </span>
                </label>
              );
            })}
          </div>
          {choiceError && (
            <p id={`${idPrefix}-choice-error`} className="text-xs text-bad">
              {choiceError}
            </p>
          )}
          <RuleHints id={`${idPrefix}-choice-rules`} rules={choiceRules} />
        </fieldset>
      )}
      {rest.map((rule, index) =>
        option.serverSize?.parameter === rule.name && rule.claimEditable ? (
          <ServerSizeFields
            key={rule.name}
            id={`${idPrefix}-${index}`}
            serverSize={{
              ...option.serverSize,
              environment: sizeEnvironment ?? option.serverSize.environment,
            }}
            serverClass={
              values[option.serverSize.classParameter] ??
              option.serverSize.lockedClass
            }
            value={values[rule.name]}
            errors={fieldErrorsOf(rule.name)}
            onValue={(v) => onValue(rule.name, v)}
          />
        ) : (
          <ParameterField
            key={`${rule.name}-${generations[parameterKey(option.registration, rule.name)] ?? 0}`}
            id={`${idPrefix}-${index}`}
            rule={rule}
            value={values[rule.name]}
            error={errorOf(rule.name)}
            inherited={rule.claimEditable && rule.value !== undefined}
            onValue={(v, parse) => onValue(rule.name, v, parse)}
          />
        ),
      )}
      <RuleHints
        id={`${idPrefix}-rules`}
        rules={optionRules}
        className="border-t border-divider pt-3"
      />
    </div>
  );
}

function initialSelection(
  section: SectionView,
  defaultValue?: PluginSelection[],
): string[] {
  const usable = (r: string) =>
    section.options.some((o) => o.registration === r && !o.disabledReason);
  if (defaultValue)
    return defaultValue.map((s) => s.registration).filter(usable);
  const preset = section.options.find((o) => o.isDefault && !o.disabledReason);
  return preset ? [preset.registration] : [];
}

function findOption(
  section: SectionView,
  registration: string,
): OptionView | undefined {
  return section.options.find((o) => o.registration === registration);
}

function isEditable(rule: ParameterRule): rule is EditableParameter {
  return rule.claimEditable;
}

function initialValues(
  section: SectionView,
  defaultValue?: PluginSelection[],
): Values {
  return Object.fromEntries(
    section.options.map((option) => {
      const stored =
        defaultValue?.find((s) => s.registration === option.registration)
          ?.parameters ?? {};
      return [
        option.registration,
        Object.fromEntries(
          option.parameters.map((rule) => [
            rule.name,
            Object.hasOwn(stored, rule.name)
              ? stored[rule.name]
              : startValue(rule),
          ]),
        ),
      ];
    }),
  );
}

function errorsOf(
  parseErrors: ParseErrors,
  registrations: string[],
): ParseErrors {
  return Object.fromEntries(
    Object.entries(parseErrors).filter(([registration]) =>
      registrations.includes(registration),
    ),
  );
}

function withPolicy(
  section: SectionView,
  values: Values,
  touched: ReadonlySet<string>,
): Values {
  return Object.fromEntries(
    Object.entries(initialValues(section)).map(([registration, starts]) => [
      registration,
      Object.fromEntries(
        Object.entries(starts).map(([name, start]) => [
          name,
          touched.has(parameterKey(registration, name)) &&
          Object.hasOwn(values[registration] ?? {}, name)
            ? values[registration][name]
            : start,
        ]),
      ),
    ]),
  );
}

function nextGenerations(
  section: SectionView,
  generations: Record<string, number>,
  touched: ReadonlySet<string>,
): Record<string, number> {
  const next = { ...generations };
  for (const option of section.options) {
    for (const rule of option.parameters) {
      const key = parameterKey(option.registration, rule.name);
      if (!touched.has(key)) next[key] = (next[key] ?? 0) + 1;
    }
  }
  return next;
}

/**
 * The start value of a field. With choices, it holds only the names of the
 * choices whose values the policy value holds, as the claim controller reads
 * that value. A name in the policy value never picks its choice.
 */
function startValue(rule: ParameterRule): unknown {
  if (!isEditable(rule)) return undefined;
  if (!rule.allowed) return rule.value;
  const names = rule.allowed.map((a) => a.name);
  const start = rule.valueNames ?? rule.value;
  if (rule.schema?.type === "array" && !rule.allowedLists)
    return Array.isArray(start) ? start.filter((n) => names.includes(n)) : [];
  return typeof start === "string" && names.includes(start) ? start : undefined;
}

function selectionsOf(
  section: SectionView,
  selected: string[],
  values: Values,
  touched: ReadonlySet<string>,
): PluginSelection[] {
  return selected.flatMap((registration) => {
    const option = findOption(section, registration);
    if (!option) return [];
    const parameters = Object.fromEntries(
      option.parameters.filter(isEditable).flatMap((rule) => {
        const value = values[registration]?.[rule.name];
        // The start value of a field with choices can hold fewer items than
        // the policy value, so a pick that equals it is not the policy value.
        const picked =
          !!rule.allowed && touched.has(parameterKey(registration, rule.name));
        const sendsPolicy =
          !picked && same(value, policyValue(option, rule.name));
        return givesNoValue(rule, value) || sendsPolicy
          ? []
          : [[rule.name, value] as const];
      }),
    );
    return Object.keys(parameters).length
      ? { section: section.name, registration, parameters }
      : { section: section.name, registration };
  });
}

function policyValue(option: OptionView, name: string): unknown {
  const rule = option.parameters.find((r) => r.name === name);
  return rule && startValue(rule);
}

function sectionErrors(
  section: SectionView,
  selected: string[],
  values: Values,
  parseErrors: ParseErrors,
  touched: ReadonlySet<string>,
): FieldError[] {
  const errors: FieldError[] = [];
  if (section.required && selected.length === 0)
    errors.push({ error: { path: section.name, message: "Choose an option" } });
  for (const registration of selected) {
    const option = findOption(section, registration);
    if (!option) continue;
    for (const rule of option.parameters.filter(isEditable)) {
      const value = values[registration]?.[rule.name];
      const key = parameterKey(registration, rule.name);
      // An untouched field sends nothing, so the policy value applies as it
      // is. With choices, the start value can hold only a part of it.
      if (!touched.has(key) && rule.allowed && rule.value !== undefined)
        continue;
      const add = (message: string, path = key) =>
        errors.push({ key, error: { path, message } });
      const parse = ownEntry(ownEntry(parseErrors, registration), rule.name);
      if (parse?.length) {
        for (const e of parse) add(e.message);
        continue;
      }
      if (option.serverSize?.parameter === rule.name) {
        for (const p of overridesProblems(value))
          add(p.message, `${key}.${p.field}`);
        continue;
      }
      const problem = valueProblem(
        option,
        rule,
        value,
        !same(value, policyValue(option, rule.name)),
      );
      if (problem?.kind === "required") add("is required");
      if (problem?.kind === "notName") add("Choose one of the choices");
      if (problem?.kind === "unknownName") {
        const list = option.choices?.parameter === rule.name;
        add(
          `${problem.name} is not an ${list ? "available" : "allowed"} choice`,
        );
      }
      if (problem?.kind === "tooFew") add(`Choose at least ${problem.min}`);
      if (problem?.kind === "tooMany") add(`Choose at most ${problem.max}`);
      if (problem?.kind === "schema")
        for (const e of problem.errors)
          add(e.message, e.path ? `${key}.${e.path}` : key);
    }
  }
  return errors;
}

/** ownEntry ignores inherited keys, so a name such as "constructor" finds nothing. */
function ownEntry<T>(
  record: Record<string, T> | undefined,
  key: string,
): T | undefined {
  return record && Object.hasOwn(record, key) ? record[key] : undefined;
}

function same(a: unknown, b: unknown): boolean {
  return JSON.stringify(a) === JSON.stringify(b);
}
