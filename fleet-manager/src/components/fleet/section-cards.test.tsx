// @vitest-environment jsdom
import { cleanup, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";
import type { Environment } from "@/generated/crds/environment";
import type { PluginRegistration } from "@/generated/crds/pluginregistration";
import { requestSchemaErrors } from "@/lib/drafts";
import { checkAllowed, claimEditable, resolve } from "@/lib/policy";
import type { OptionView, SectionView } from "@/lib/policy/types";
import { SectionCards } from "./section-cards";

afterEach(cleanup);

// The allowed list of an Environment, with the values that must never show.
const allowedFromEnvironment = [
  {
    name: "sqs",
    label: "SQS access",
    value: "arn:aws:iam::aws:policy/AmazonSQSFullAccess",
  },
  {
    name: "s3",
    label: "S3 read",
    value: "arn:aws:iam::aws:policy/AmazonS3ReadOnlyAccess",
  },
  {
    name: "sns",
    label: "SNS publish",
    value: {
      role: "roles/pubsub.publisher",
      resource: "projects/acme/topics/{{ .namespace }}-*",
    },
  },
];

const awsRole = (value?: unknown): OptionView => ({
  registration: "aws-connectors-role",
  label: "Role for each cluster",
  isDefault: false,
  parameters: [
    {
      name: "policies",
      label: "Policies",
      schema: { type: "array", items: { type: "string" } },
      claimEditable: true,
      allowed: allowedFromEnvironment,
      value,
    },
    {
      name: "boundaryPolicies",
      label: "Admin policies",
      claimEditable: false,
      summary: "3 policies",
    },
    {
      name: "retentionDays",
      label: "Retention in days",
      schema: { type: "integer", minimum: 1, maximum: 365 },
      claimEditable: true,
      value: 30,
    },
  ],
});

const section = (
  overrides: Partial<SectionView> = {},
  option = awsRole(),
): SectionView => ({
  name: "connectors-permissions",
  label: "Connectors permissions",
  selection: "One",
  emptyOptionLabel: "No cloud permissions",
  required: false,
  options: [{ ...option, isDefault: true }],
  ...overrides,
});

describe("SectionCards", () => {
  it("renders an array parameter with allowed as checkboxes with the labels and submits the names", async () => {
    const onChange = vi.fn();
    const { container } = render(
      <SectionCards section={section()} onChange={onChange} />,
    );
    const group = screen.getByRole("group", { name: "Policies" });
    const boxes = within(group).getAllByRole("checkbox");
    const names = boxes.map(
      (b) => b.getAttribute("aria-label") ?? b.textContent,
    );
    expect(names).toEqual(["SQS access", "S3 read", "SNS publish"]);
    expect(boxes.every((b) => b.getAttribute("aria-checked") === "false")).toBe(
      true,
    );

    await userEvent.click(boxes[names.indexOf("S3 read")]);
    await userEvent.click(boxes[names.indexOf("SQS access")]);
    expect(onChange).toHaveBeenLastCalledWith(
      [
        {
          section: "connectors-permissions",
          registration: "aws-connectors-role",
          parameters: { policies: ["sqs", "s3"] },
        },
      ],
      [],
    );

    for (const choice of allowedFromEnvironment) {
      expect(container.innerHTML).not.toContain(
        typeof choice.value === "string" ? choice.value : choice.value.resource,
      );
    }
    expect(container.innerHTML).not.toContain("roles/pubsub.publisher");
  });

  it("preselects only the names that the environment value holds", () => {
    render(<SectionCards section={section({}, awsRole(["s3", "unknown"]))} />);
    const group = screen.getByRole("group", { name: "Policies" });
    const checked = within(group)
      .getAllByRole("checkbox")
      .filter((b) => b.getAttribute("aria-checked") === "true")
      .map((b) => b.getAttribute("aria-label"));
    expect(checked).toEqual(["S3 read"]);
  });

  it("hides the empty option when the section is required", () => {
    const { rerender } = render(<SectionCards section={section()} />);
    expect(
      screen.getByRole("radio", { name: /No cloud permissions/ }),
    ).toBeTruthy();
    rerender(<SectionCards section={section({ required: true })} />);
    expect(
      screen.queryByRole("radio", { name: /No cloud permissions/ }),
    ).toBeNull();
  });

  it("marks the default option and preselects it", () => {
    render(
      <SectionCards
        section={section({
          name: "backup-storage",
          label: "Backup storage",
          emptyOptionLabel: "No backups",
          options: [
            {
              registration: "s3",
              label: "New S3 bucket",
              isDefault: false,
              parameters: [],
            },
            {
              registration: "existing-object-storage",
              label: "Existing bucket",
              isDefault: true,
              parameters: [],
            },
          ],
        })}
      />,
    );
    const option = screen.getByRole("radio", {
      name: /Existing bucket/,
    }) as HTMLInputElement;
    expect(option.checked).toBe(true);
    expect(
      screen.getByRole("radio", { name: /Existing bucket/ }).closest("label")
        ?.textContent,
    ).toContain("Default");
    expect(
      screen.getByRole("radio", { name: /New S3 bucket/ }).closest("label")
        ?.textContent,
    ).not.toContain("Default");
  });

  it("shows the schema error of an editable parameter at its field", async () => {
    const onChange = vi.fn();
    render(<SectionCards section={section()} onChange={onChange} />);
    const input = screen.getByRole("spinbutton", { name: "Retention in days" });
    await userEvent.clear(input);
    await userEvent.type(input, "500");
    expect(input.getAttribute("aria-invalid")).toBe("true");
    const describedBy = input.getAttribute("aria-describedby")!;
    expect(document.getElementById(describedBy)?.textContent).toBe(
      "must be <= 365",
    );
    expect(onChange.mock.lastCall![1]).toEqual([
      { path: "aws-connectors-role/retentionDays", message: "must be <= 365" },
    ]);
  });

  it("sends no parameter for a field without choices that is set back to the Environment value", async () => {
    const onChange = vi.fn();
    render(<SectionCards section={section()} onChange={onChange} />);
    const input = screen.getByRole("spinbutton", { name: "Retention in days" });
    await userEvent.clear(input);
    await userEvent.type(input, "40");
    await userEvent.clear(input);
    await userEvent.type(input, "30");
    expect(onChange.mock.lastCall).toEqual([
      [
        {
          section: "connectors-permissions",
          registration: "aws-connectors-role",
        },
      ],
      [],
    ]);
  });

  it("shows a locked parameter as its summary, set by the admin", () => {
    render(<SectionCards section={section()} />);
    const locked = screen.getByRole("group", { name: "Admin policies" });
    expect(locked.textContent).toContain("3 policies");
    expect(locked.textContent).toContain("Set by your admin");
  });

  it("forgets a YAML error when new options remove its option", async () => {
    const onChange = vi.fn();
    const option: OptionView = {
      registration: "tuning",
      label: "Tuning",
      isDefault: true,
      parameters: [
        {
          name: "overrides",
          label: "Overrides",
          schema: { type: "object" },
          claimEditable: true,
        },
      ],
    };
    const { rerender } = render(
      <SectionCards section={section({}, option)} onChange={onChange} />,
    );
    // user-event reads "[" as the start of a key name, so "[[" types one "[".
    await userEvent.type(
      screen.getByRole("textbox", { name: "Overrides" }),
      "a: [[",
    );
    rerender(
      <SectionCards section={section({ options: [] })} onChange={onChange} />,
    );
    rerender(
      <SectionCards section={section({}, option)} onChange={onChange} />,
    );
    await userEvent.click(screen.getByRole("radio", { name: /Tuning/ }));
    expect(onChange.mock.lastCall![1]).toEqual([]);
  });

  it("forgets a YAML error when its option is chosen again", async () => {
    const onChange = vi.fn();
    const option: OptionView = {
      registration: "tuning",
      label: "Tuning",
      isDefault: true,
      parameters: [
        {
          name: "overrides",
          label: "Overrides",
          schema: { type: "object" },
          claimEditable: true,
        },
      ],
    };
    render(<SectionCards section={section({}, option)} onChange={onChange} />);
    // user-event reads "[" as the start of a key name, so "[[" types one "[".
    await userEvent.type(
      screen.getByRole("textbox", { name: "Overrides" }),
      "a: [[",
    );
    await userEvent.click(
      screen.getByRole("radio", { name: /No cloud permissions/ }),
    );
    await userEvent.click(screen.getByRole("radio", { name: /Tuning/ }));
    expect(onChange.mock.lastCall![1]).toEqual([]);
  });

  it("reports a YAML parameter that does not parse", async () => {
    const onChange = vi.fn();
    const option: OptionView = {
      registration: "tuning",
      label: "Tuning",
      isDefault: true,
      parameters: [
        {
          name: "overrides",
          label: "Overrides",
          schema: { type: "object" },
          claimEditable: true,
        },
      ],
    };
    render(<SectionCards section={section({}, option)} onChange={onChange} />);
    // user-event reads "[" as the start of a key name, so "[[" types one "[".
    await userEvent.type(
      screen.getByRole("textbox", { name: "Overrides" }),
      "a: [[",
    );
    const [, errors] = onChange.mock.lastCall!;
    expect(errors).toEqual([
      { path: "tuning/overrides", message: expect.stringMatching(/^Line 1: /) },
    ]);
  });

  describe("a map of strings", () => {
    const tagged: OptionView = {
      registration: "tuning",
      label: "Tuning",
      isDefault: true,
      parameters: [
        {
          name: "tags",
          label: "Tags",
          schema: { type: "object", additionalProperties: { type: "string" } },
          claimEditable: true,
        },
      ],
    };

    it("edits the map as key and value rows and submits it", async () => {
      const onChange = vi.fn();
      render(
        <SectionCards section={section({}, tagged)} onChange={onChange} />,
      );
      await userEvent.click(
        screen.getByRole("button", { name: "Add an entry" }),
      );
      await userEvent.type(
        screen.getByRole("textbox", { name: "Key" }),
        "team",
      );
      await userEvent.type(
        screen.getByRole("textbox", { name: "Value" }),
        "orders",
      );
      expect(onChange).toHaveBeenLastCalledWith(
        [
          {
            section: "connectors-permissions",
            registration: "tuning",
            parameters: { tags: { team: "orders" } },
          },
        ],
        [],
      );
    });

    it("reports a key that the map sets twice", async () => {
      const onChange = vi.fn();
      render(
        <SectionCards
          section={section({}, tagged)}
          defaultValue={[
            {
              section: "connectors-permissions",
              registration: "tuning",
              parameters: { tags: { team: "orders" } },
            },
          ]}
          onChange={onChange}
        />,
      );
      await userEvent.click(
        screen.getByRole("button", { name: "Add an entry" }),
      );
      await userEvent.type(
        screen.getAllByRole("textbox", { name: "Key" })[1],
        "team",
      );
      expect(onChange.mock.lastCall![1]).toEqual([
        { path: "tuning/tags", message: "team is set twice" },
      ]);
    });

    describe("with a value of the environment", () => {
      const inherited: OptionView = {
        ...tagged,
        parameters: [
          {
            name: "tags",
            label: "Tags",
            schema: {
              type: "object",
              additionalProperties: { type: "string" },
            },
            claimEditable: true,
            value: { team: "platform" },
          },
        ],
      };

      it("submits {} for a map set to empty", async () => {
        const onChange = vi.fn();
        render(
          <SectionCards section={section({}, inherited)} onChange={onChange} />,
        );
        await userEvent.click(
          screen.getByRole("button", { name: "Remove entry 1" }),
        );
        await userEvent.click(
          screen.getByRole("button", { name: "Set to an empty map" }),
        );
        expect(onChange).toHaveBeenLastCalledWith(
          [
            {
              section: "connectors-permissions",
              registration: "tuning",
              parameters: { tags: {} },
            },
          ],
          [],
        );
      });

      it("submits no value once the map goes back to the inherited value", async () => {
        const onChange = vi.fn();
        render(
          <SectionCards
            section={section({}, inherited)}
            defaultValue={[
              {
                section: "connectors-permissions",
                registration: "tuning",
                parameters: { tags: {} },
              },
            ]}
            onChange={onChange}
          />,
        );
        expect(
          screen.getByText("Empty map, overrides the inherited value"),
        ).toBeTruthy();
        await userEvent.click(
          screen.getByRole("button", { name: "Use the inherited value" }),
        );
        expect(onChange).toHaveBeenLastCalledWith(
          [{ section: "connectors-permissions", registration: "tuning" }],
          [],
        );
      });
    });

    it("offers no empty map without a value of the environment", () => {
      render(<SectionCards section={section({}, tagged)} />);
      expect(
        screen.queryByRole("button", { name: "Set to an empty map" }),
      ).toBeNull();
    });
  });

  it("takes a new policy default and keeps a value that the user set", async () => {
    const onChange = vi.fn();
    const policy = (retention: number, bucket: string): OptionView => ({
      registration: "aws-s3",
      label: "New bucket",
      isDefault: true,
      parameters: [
        {
          name: "retentionDays",
          label: "Retention in days",
          schema: { type: "integer" },
          claimEditable: true,
          value: retention,
        },
        {
          name: "bucketClass",
          label: "Bucket class",
          schema: { type: "string" },
          claimEditable: true,
          value: bucket,
        },
      ],
    });
    const { rerender } = render(
      <SectionCards
        section={section({}, policy(30, "standard"))}
        onChange={onChange}
      />,
    );
    const bucket = screen.getByRole("textbox", { name: "Bucket class" });
    await userEvent.clear(bucket);
    await userEvent.type(bucket, "cold");
    rerender(
      <SectionCards
        section={section({}, policy(60, "archive"))}
        onChange={onChange}
      />,
    );
    expect(
      (
        screen.getByRole("spinbutton", {
          name: "Retention in days",
        }) as HTMLInputElement
      ).value,
    ).toBe("60");
    expect(onChange).toHaveBeenLastCalledWith(
      [
        {
          section: "connectors-permissions",
          registration: "aws-s3",
          parameters: { bucketClass: "cold" },
        },
      ],
      [],
    );
  });

  it("shows a new policy default in a YAML field that nobody edited", () => {
    const policy = (value: unknown): OptionView => ({
      registration: "tuning",
      label: "Tuning",
      isDefault: true,
      parameters: [
        {
          name: "overrides",
          label: "Overrides",
          schema: { type: "object" },
          claimEditable: true,
          value,
        },
      ],
    });
    const { rerender } = render(
      <SectionCards section={section({}, policy({ a: 1 }))} />,
    );
    rerender(<SectionCards section={section({}, policy({ a: 2 }))} />);
    expect(
      (
        screen.getByRole("textbox", {
          name: "Overrides",
        }) as HTMLTextAreaElement
      ).value,
    ).toBe("a: 2\n");
  });

  describe("a cleared required YAML parameter", () => {
    const tuning = (value?: unknown): OptionView => ({
      registration: "tuning",
      label: "Tuning",
      isDefault: true,
      parameters: [
        {
          name: "overrides",
          label: "Overrides",
          schema: { type: "object" },
          required: true,
          claimEditable: true,
          ...(value !== undefined && { value }),
        },
      ],
    });

    it("shows the required error at its field when the policy gives no value", async () => {
      render(<SectionCards section={section({}, tuning())} />);
      const box = screen.getByRole("textbox", { name: "Overrides" });
      await userEvent.type(box, "a: 1");
      await userEvent.clear(box);
      expect(box.getAttribute("aria-invalid")).toBe("true");
      expect(
        document.getElementById(box.getAttribute("aria-describedby")!)
          ?.textContent,
      ).toBe("is required");
    });

    it("leaves the selection with no error and says that the policy value applies", async () => {
      const onChange = vi.fn();
      render(
        <SectionCards
          section={section({}, tuning({ a: 1 }))}
          onChange={onChange}
        />,
      );
      await userEvent.clear(screen.getByRole("textbox", { name: "Overrides" }));
      const box = screen.getByRole("textbox", {
        name: "Overrides",
        description: "No value. The inherited value applies.",
      });
      expect(box.getAttribute("aria-invalid")).toBeNull();
      expect(onChange).toHaveBeenLastCalledWith(
        [{ section: "connectors-permissions", registration: "tuning" }],
        [],
      );
    });
  });

  it.each([
    [
      "more than maxItems",
      { maxItems: 1 },
      ["S3 read", "SQS access"],
      "Choose at most 1",
    ],
    ["fewer than minItems", { minItems: 1 }, [], "Choose at least 1"],
  ])("reports an allowed list with %s", async (_, bounds, clicks, message) => {
    const onChange = vi.fn();
    const option = awsRole(["s3"]);
    option.parameters = option.parameters.map((rule) =>
      rule.name === "policies"
        ? {
            ...rule,
            schema: { type: "array", items: { type: "string" }, ...bounds },
          }
        : rule,
    );
    render(<SectionCards section={section({}, option)} onChange={onChange} />);
    const group = screen.getByRole("group", { name: "Policies" });
    await userEvent.click(
      within(group).getByRole("checkbox", { name: "S3 read" }),
    );
    for (const name of clicks)
      await userEvent.click(within(group).getByRole("checkbox", { name }));
    expect(onChange.mock.lastCall![1]).toEqual([
      { path: "aws-connectors-role/policies", message },
    ]);
  });

  it("describes an allowed list by its error when a choice is named error", async () => {
    const option = awsRole(["s3"]);
    option.parameters = option.parameters.map((rule) =>
      rule.name === "policies"
        ? {
            ...rule,
            schema: { type: "array", items: { type: "string" }, minItems: 1 },
            allowed: [
              { name: "error", label: "Error log" },
              { name: "s3", label: "S3 read" },
            ],
          }
        : rule,
    );
    render(<SectionCards section={section({}, option)} />);
    const group = screen.getByRole("group", { name: "Policies" });
    await userEvent.click(
      within(group).getByRole("checkbox", { name: "S3 read" }),
    );
    expect(
      document.getElementById(group.getAttribute("aria-describedby")!)
        ?.textContent,
    ).toBe("Choose at least 1");
  });

  describe("an empty string", () => {
    const option = (
      schema: Record<string, unknown>,
      value: string,
      required = false,
    ): OptionView => ({
      registration: "naming",
      label: "Naming",
      isDefault: true,
      parameters: [
        {
          name: "prefix",
          label: "Prefix",
          schema,
          claimEditable: true,
          value,
          ...(required && { required }),
        },
      ],
    });

    it("keeps a cleared inherited string as an empty override", async () => {
      const onChange = vi.fn();
      render(
        <SectionCards
          section={section({}, option({ type: "string" }, "team-"))}
          onChange={onChange}
        />,
      );
      await userEvent.clear(screen.getByRole("textbox", { name: "Prefix" }));
      expect(onChange).toHaveBeenLastCalledWith(
        [
          {
            section: "connectors-permissions",
            registration: "naming",
            parameters: { prefix: "" },
          },
        ],
        [],
      );
    });

    it("checks an empty string against the schema", async () => {
      const onChange = vi.fn();
      render(
        <SectionCards
          section={section(
            {},
            option({ type: "string", minLength: 1 }, "team-"),
          )}
          onChange={onChange}
        />,
      );
      await userEvent.clear(screen.getByRole("textbox", { name: "Prefix" }));
      expect(onChange.mock.lastCall![1]).toEqual([
        {
          path: "naming/prefix",
          message: "must NOT have fewer than 1 characters",
        },
      ]);
    });

    it.each([
      ["an optional", false],
      ["a required", true],
    ])(
      "lets a select of %s parameter pick an empty enum value",
      async (_, required) => {
        const onChange = vi.fn();
        render(
          <SectionCards
            section={section(
              {},
              option(
                { type: "string", enum: ["", "enabled"] },
                "enabled",
                required,
              ),
            )}
            onChange={onChange}
          />,
        );
        await userEvent.selectOptions(
          screen.getByRole("combobox", { name: "Prefix" }),
          "Empty",
        );
        expect(onChange.mock.lastCall![0]).toEqual([
          {
            section: "connectors-permissions",
            registration: "naming",
            parameters: { prefix: "" },
          },
        ]);
        expect(onChange.mock.lastCall![1]).toEqual([]);
      },
    );
  });

  it("checks a typed empty list against the schema of a required parameter with a policy value", async () => {
    const onChange = vi.fn();
    const option: OptionView = {
      registration: "tuning",
      label: "Tuning",
      isDefault: true,
      parameters: [
        {
          name: "zones",
          label: "Zones",
          schema: { type: "array", items: { type: "string" }, minItems: 1 },
          required: true,
          claimEditable: true,
          value: ["a"],
        },
      ],
    };
    render(<SectionCards section={section({}, option)} onChange={onChange} />);
    const zones = screen.getByRole("textbox", { name: "Zones" });
    await userEvent.clear(zones);
    // user-event reads "[" as the start of a key name, so "[[" types one "[".
    await userEvent.type(zones, "[[]");
    expect(onChange.mock.lastCall![1]).toEqual([
      { path: "tuning/zones", message: "must NOT have fewer than 1 items" },
    ]);
    expect(
      screen.queryByText("No value. The inherited value applies."),
    ).toBeNull();
  });

  it("checks an empty list against the schema of an optional parameter", async () => {
    const onChange = vi.fn();
    const option: OptionView = {
      registration: "tuning",
      label: "Tuning",
      isDefault: true,
      parameters: [
        {
          name: "zones",
          label: "Zones",
          schema: { type: "array", items: { type: "string" }, minItems: 1 },
          claimEditable: true,
          value: ["a"],
        },
      ],
    };
    render(<SectionCards section={section({}, option)} onChange={onChange} />);
    const zones = screen.getByRole("textbox", { name: "Zones" });
    await userEvent.clear(zones);
    // user-event reads "[" as the start of a key name, so "[[" types one "[".
    await userEvent.type(zones, "[[]");
    expect(onChange.mock.lastCall![1]).toEqual([
      { path: "tuning/zones", message: "must NOT have fewer than 1 items" },
    ]);
  });

  it("reports a picked name that the new allowed list no longer holds", async () => {
    const onChange = vi.fn();
    const { rerender } = render(
      <SectionCards section={section()} onChange={onChange} />,
    );
    const group = screen.getByRole("group", { name: "Policies" });
    await userEvent.click(
      within(group).getByRole("checkbox", { name: "S3 read" }),
    );
    const narrowed = awsRole();
    narrowed.parameters = narrowed.parameters.map((rule) =>
      rule.name === "policies" && rule.claimEditable
        ? {
            ...rule,
            allowed: allowedFromEnvironment.filter((a) => a.name !== "s3"),
          }
        : rule,
    );
    rerender(
      <SectionCards section={section({}, narrowed)} onChange={onChange} />,
    );
    expect(onChange.mock.lastCall![1]).toEqual([
      {
        path: "aws-connectors-role/policies",
        message: "s3 is not an allowed choice",
      },
    ]);
  });

  it("drops a selected option that new options disable", () => {
    const onChange = vi.fn();
    const { rerender } = render(
      <SectionCards
        section={section({ required: true })}
        onChange={onChange}
      />,
    );
    rerender(
      <SectionCards
        section={section(
          { required: true },
          { ...awsRole(), disabledReason: "Needs an IAM role" },
        )}
        onChange={onChange}
      />,
    );
    expect(onChange).toHaveBeenLastCalledWith(
      [],
      [{ path: "connectors-permissions", message: "Choose an option" }],
    );
  });

  it("drops a selected option that the new options no longer hold", () => {
    const onChange = vi.fn();
    const { rerender } = render(
      <SectionCards section={section()} onChange={onChange} />,
    );
    expect(onChange.mock.lastCall![0]).toEqual([
      {
        section: "connectors-permissions",
        registration: "aws-connectors-role",
      },
    ]);
    rerender(
      <SectionCards
        section={section({
          options: [
            {
              registration: "other",
              label: "Other",
              isDefault: false,
              parameters: [],
            },
          ],
        })}
        onChange={onChange}
      />,
    );
    expect(onChange).toHaveBeenLastCalledWith([], []);
    expect(
      (
        screen.getByRole("radio", {
          name: /No cloud permissions/,
        }) as HTMLInputElement
      ).checked,
    ).toBe(true);
  });

  it("greys an option that cannot be chosen and says why", () => {
    render(
      <SectionCards
        section={section({
          options: [
            {
              registration: "aws-ebs",
              label: "Encrypted volumes",
              isDefault: false,
              disabledReason: "Needs an encryption key",
              parameters: [],
            },
          ],
        })}
      />,
    );
    const option = screen.getByRole("radio", {
      name: /Encrypted volumes/,
    }) as HTMLInputElement;
    expect(option.disabled).toBe(true);
    expect(option.closest("label")?.textContent).toContain(
      "Needs an encryption key",
    );
  });

  it("reports a required section without a selection on its first call, and clears it on a pick", async () => {
    const onChange = vi.fn();
    render(
      <SectionCards
        section={section({
          required: true,
          options: [
            {
              registration: "other",
              label: "Other",
              isDefault: false,
              parameters: [],
            },
          ],
        })}
        onChange={onChange}
      />,
    );
    expect(onChange.mock.calls[0]).toEqual([
      [],
      [{ path: "connectors-permissions", message: "Choose an option" }],
    ]);
    await userEvent.click(screen.getByRole("radio", { name: /Other/ }));
    expect(onChange).toHaveBeenLastCalledWith(
      [{ section: "connectors-permissions", registration: "other" }],
      [],
    );
  });

  it("reports a picked card that a refresh removed", async () => {
    const onChange = vi.fn();
    const storage = (names: string[]): SectionView =>
      section({
        name: "secondary-storage",
        label: "Secondary storage",
        emptyOptionLabel: undefined,
        required: true,
        options: [
          {
            registration: "search-store",
            label: "New search store",
            isDefault: true,
            parameters: [
              {
                name: "preset",
                label: "Preset",
                claimEditable: true,
                value: "small",
              },
            ],
            choices: {
              parameter: "preset",
              items: names.map((name) => ({ name })),
            },
          },
        ],
      });
    const { rerender } = render(
      <SectionCards
        section={storage(["small", "large"])}
        onChange={onChange}
      />,
    );
    await userEvent.click(screen.getByRole("radio", { name: /large/ }));
    rerender(<SectionCards section={storage(["small"])} onChange={onChange} />);
    expect(onChange.mock.lastCall![1]).toEqual([
      {
        path: "search-store/preset",
        message: "large is not an available choice",
      },
    ]);
    const cards = screen.getByRole("group", { name: "Preset" });
    expect(
      document.getElementById(cards.getAttribute("aria-describedby")!)
        ?.textContent,
    ).toBe("large is not an available choice");
  });

  it("leaves a policy value that the card does not change to the claim controller", () => {
    const onChange = vi.fn();
    render(
      <SectionCards
        section={section({
          name: "secondary-storage",
          label: "Secondary storage",
          emptyOptionLabel: undefined,
          required: true,
          options: [
            {
              registration: "search-store",
              label: "New search store",
              isDefault: true,
              parameters: [
                {
                  name: "preset",
                  label: "Preset",
                  claimEditable: true,
                  value: "small",
                },
              ],
              choices: { parameter: "preset", items: [{ name: "large" }] },
            },
          ],
        })}
        onChange={onChange}
      />,
    );
    expect(onChange.mock.lastCall![1]).toEqual([]);
  });

  it("asks for a choice in place of a value that is no name", () => {
    const onChange = vi.fn();
    render(
      <SectionCards
        section={section()}
        defaultValue={[
          {
            section: "connectors-permissions",
            registration: "aws-connectors-role",
            parameters: { policies: { s3: true } },
          },
        ]}
        onChange={onChange}
      />,
    );
    expect(onChange.mock.lastCall![1]).toEqual([
      {
        path: "aws-connectors-role/policies",
        message: "Choose one of the choices",
      },
    ]);
  });

  it("sets the parameter of a choice from its card", async () => {
    const onChange = vi.fn();
    render(
      <SectionCards
        section={section({
          name: "secondary-storage",
          label: "Secondary storage",
          emptyOptionLabel: undefined,
          required: true,
          options: [
            {
              registration: "search-store",
              label: "New search store",
              isDefault: true,
              parameters: [
                {
                  name: "preset",
                  label: "Preset",
                  claimEditable: true,
                  value: "small",
                },
              ],
              choices: {
                parameter: "preset",
                items: [
                  { name: "small", specs: [{ label: "Nodes", value: "1" }] },
                  {
                    name: "large",
                    specs: [
                      { label: "Nodes", value: "3" },
                      { label: "Memory", value: "8 GiB" },
                    ],
                  },
                ],
              },
            },
          ],
        })}
        onChange={onChange}
      />,
    );
    await userEvent.click(screen.getByRole("radio", { name: /large/ }));
    expect(onChange).toHaveBeenLastCalledWith(
      [
        {
          section: "secondary-storage",
          registration: "search-store",
          parameters: { preset: "large" },
        },
      ],
      [],
    );
  });

  describe("registrations whose names start the same", () => {
    // A number parameter of one registration, invalid above 365.
    const daysOption = (
      registration: string,
      label: string,
      value: unknown = 30,
      name = "b",
    ): OptionView => ({
      registration,
      label: `Option ${registration}`,
      isDefault: false,
      parameters: [
        {
          name,
          label,
          schema: { type: "integer", minimum: 1, maximum: 365 },
          claimEditable: true,
          value,
        },
      ],
    });
    const prefixedOptions = (...options: OptionView[]) =>
      section({ selection: "Many", options });
    const picked = (...registrations: string[]) =>
      registrations.map((registration) => ({
        section: "connectors-permissions",
        registration,
      }));

    it("shows the error of a parameter only under its own registration", async () => {
      const onChange = vi.fn();
      render(
        <SectionCards
          section={prefixedOptions(
            daysOption("a", "Days of a"),
            daysOption("a.b", "Days of a.b"),
          )}
          defaultValue={picked("a", "a.b")}
          onChange={onChange}
        />,
      );
      const inAB = screen.getByRole("spinbutton", { name: "Days of a.b" });
      await userEvent.clear(inAB);
      await userEvent.type(inAB, "500");
      expect(inAB.getAttribute("aria-invalid")).toBe("true");
      expect(
        screen
          .getByRole("spinbutton", { name: "Days of a" })
          .getAttribute("aria-invalid"),
      ).toBeNull();
      expect(onChange.mock.lastCall![1]).toEqual([
        { path: "a.b/b", message: "must be <= 365" },
      ]);
    });

    it("leaves a.b untouched when a parameter of a is edited", async () => {
      const onChange = vi.fn();
      const options = (defaultOfAB: number) =>
        prefixedOptions(
          daysOption("a", "Days of a"),
          daysOption("a.b", "Days of a.b", defaultOfAB),
        );
      const { rerender } = render(
        <SectionCards
          section={options(500)}
          defaultValue={picked("a", "a.b")}
          onChange={onChange}
        />,
      );
      const inA = screen.getByRole("spinbutton", { name: "Days of a" });
      await userEvent.clear(inA);
      await userEvent.type(inA, "40");
      // The page gets the error of the policy value, but nobody edited the field.
      expect(onChange.mock.lastCall![1]).toEqual([
        { path: "a.b/b", message: "must be <= 365" },
      ]);
      expect(
        screen
          .getByRole("spinbutton", { name: "Days of a.b" })
          .getAttribute("aria-invalid"),
      ).toBeNull();
      rerender(
        <SectionCards
          section={options(200)}
          defaultValue={picked("a", "a.b")}
          onChange={onChange}
        />,
      );
      expect(
        (
          screen.getByRole("spinbutton", {
            name: "Days of a.b",
          }) as HTMLInputElement
        ).value,
      ).toBe("200");
      expect(
        (
          screen.getByRole("spinbutton", {
            name: "Days of a",
          }) as HTMLInputElement
        ).value,
      ).toBe("40");
    });

    it("follows a new policy default in a parameter whose registration and name join like an edited one", async () => {
      const onChange = vi.fn();
      const options = (start: number) =>
        prefixedOptions(
          daysOption("a", "Days of a", start, "b.c"),
          daysOption("a.b", "Days of a.b", start, "c"),
        );
      const { rerender } = render(
        <SectionCards
          section={options(30)}
          defaultValue={picked("a", "a.b")}
          onChange={onChange}
        />,
      );
      const inAB = screen.getByRole("spinbutton", { name: "Days of a.b" });
      await userEvent.clear(inAB);
      await userEvent.type(inAB, "40");
      rerender(
        <SectionCards
          section={options(60)}
          defaultValue={picked("a", "a.b")}
          onChange={onChange}
        />,
      );
      expect(
        (
          screen.getByRole("spinbutton", {
            name: "Days of a",
          }) as HTMLInputElement
        ).value,
      ).toBe("60");
      expect(
        (
          screen.getByRole("spinbutton", {
            name: "Days of a.b",
          }) as HTMLInputElement
        ).value,
      ).toBe("40");
    });

    it("forgets the YAML error of a.b when a.b leaves the selection and a stays", async () => {
      const onChange = vi.fn();
      const yamlOption = (registration: string): OptionView => ({
        registration,
        label: `Option ${registration}`,
        isDefault: false,
        parameters: [
          {
            name: "overrides",
            label: `Overrides of ${registration}`,
            schema: { type: "object" },
            claimEditable: true,
          },
        ],
      });
      render(
        <SectionCards
          section={prefixedOptions(yamlOption("a"), yamlOption("a.b"))}
          defaultValue={picked("a", "a.b")}
          onChange={onChange}
        />,
      );
      // user-event reads "[" as the start of a key name, so "[[" types one "[".
      await userEvent.type(
        screen.getByRole("textbox", { name: "Overrides of a.b" }),
        "a: [[",
      );
      await userEvent.click(
        screen.getByRole("checkbox", { name: "Option a.b" }),
      );
      await userEvent.click(
        screen.getByRole("checkbox", { name: "Option a.b" }),
      );
      expect(onChange.mock.lastCall![1]).toEqual([]);
    });

    it("reports a schema error inside an object parameter under the registration and the parameter", async () => {
      const onChange = vi.fn();
      const option: OptionView = {
        registration: "a.b",
        label: "Option a.b",
        isDefault: false,
        parameters: [
          {
            name: "overrides",
            label: "Overrides",
            schema: {
              type: "object",
              required: ["days"],
              properties: { days: { type: "integer" } },
            },
            claimEditable: true,
          },
        ],
      };
      render(
        <SectionCards
          section={prefixedOptions(option)}
          defaultValue={picked("a.b")}
          onChange={onChange}
        />,
      );
      await userEvent.type(
        screen.getByRole("textbox", { name: "Overrides" }),
        "x: 1",
      );
      expect(onChange.mock.lastCall![1]).toEqual([
        { path: "a.b/overrides.days", message: "is required" },
      ]);
    });

    it("keeps a parameter named constructor working after a sibling parameter is edited", async () => {
      const onChange = vi.fn();
      const option: OptionView = {
        ...daysOption("a", "Days of a"),
        parameters: [
          ...daysOption("a", "Days of a").parameters,
          ...daysOption("a", "Constructor of a", 30, "constructor").parameters,
        ],
      };
      render(
        <SectionCards
          section={prefixedOptions(option)}
          defaultValue={picked("a")}
          onChange={onChange}
        />,
      );
      const inA = screen.getByRole("spinbutton", { name: "Days of a" });
      await userEvent.clear(inA);
      await userEvent.type(inA, "40");
      expect(onChange.mock.lastCall![1]).toEqual([]);
    });

    it("keeps a registration named constructor working", () => {
      const onChange = vi.fn();
      render(
        <SectionCards
          section={prefixedOptions(
            daysOption("constructor", "Keys of constructor", 30, "keys"),
          )}
          defaultValue={picked("constructor")}
          onChange={onChange}
        />,
      );
      expect(onChange.mock.lastCall![1]).toEqual([]);
    });

    it("names each field by its own label when the registration and parameter names join with a dash", () => {
      render(
        <SectionCards
          section={prefixedOptions(
            daysOption("a", "Days of a", 30, "b-x"),
            daysOption("a-b", "Days of a-b", 30, "x"),
          )}
          defaultValue={picked("a", "a-b")}
        />,
      );
      const inA = screen.getByRole("spinbutton", { name: "Days of a" });
      const inAB = screen.getByRole("spinbutton", { name: "Days of a-b" });
      expect(inA).not.toBe(inAB);
    });
  });

  describe("rules of the schema", () => {
    const ruled: OptionView = {
      registration: "team-bucket",
      label: "Team bucket",
      isDefault: false,
      schema: {
        type: "object",
        "x-kubernetes-validations": [
          {
            rule: "self.min <= self.max",
            message: "min must not be above max",
          },
        ],
      },
      parameters: [
        {
          name: "name",
          label: "Bucket name",
          schema: {
            type: "string",
            "x-kubernetes-validations": [
              {
                rule: "self.startsWith('team-')",
                message: "name must start with team-",
              },
            ],
          },
          claimEditable: true,
          value: "team-a",
        },
        {
          name: "limits",
          label: "Limits",
          schema: {
            type: "object",
            properties: {
              cpu: {
                type: "integer",
                "x-kubernetes-validations": [{ rule: "self > 0" }],
              },
            },
          },
          claimEditable: true,
        },
        {
          name: "bucket",
          label: "Shared bucket",
          schema: {
            type: "string",
            "x-kubernetes-validations": [
              { rule: "self != ''", message: "bucket must not be empty" },
            ],
          },
          claimEditable: false,
          summary: "shared",
        },
      ],
    };

    // The text of each element that describes the field.
    const descriptionOf = (field: HTMLElement) =>
      (field.getAttribute("aria-describedby") ?? "")
        .split(" ")
        .map((id) => document.getElementById(id)?.textContent ?? "")
        .join("\n");

    it("shows the rule of a parameter under its field, checked after the save", () => {
      render(<SectionCards section={section({}, ruled)} />);

      const description = descriptionOf(
        screen.getByRole("textbox", { name: "Bucket name" }),
      );

      expect(description).toContain("name must start with team-");
      expect(description).toContain("Checked after you save");
    });

    it("shows the rule text when a rule has no message, with its path inside the parameter", () => {
      render(<SectionCards section={section({}, ruled)} />);

      const description = descriptionOf(
        screen.getByRole("textbox", { name: "Limits" }),
      );

      expect(description).toContain("cpu");
      expect(description).toContain("self > 0");
    });

    it("shows the rules of the registration that span parameters under the option", async () => {
      render(
        <SectionCards
          section={section({ options: [{ ...ruled, isDefault: false }] })}
        />,
      );
      expect(screen.queryByText(/min must not be above max/)).toBeNull();

      await userEvent.click(screen.getByRole("radio", { name: /Team bucket/ }));

      expect(screen.getByText(/min must not be above max/)).toBeTruthy();
    });

    it("shows the rule of a parameter that the choice cards set under the cards", () => {
      const withCards: OptionView = {
        registration: "search-store",
        label: "New search store",
        isDefault: true,
        parameters: [
          {
            name: "preset",
            label: "Preset",
            schema: {
              type: "string",
              "x-kubernetes-validations": [
                { rule: "self != 'large'", message: "large is retired" },
              ],
            },
            claimEditable: true,
            value: "small",
          },
        ],
        choices: {
          parameter: "preset",
          items: [{ name: "small" }, { name: "large" }],
        },
      };
      render(<SectionCards section={section({}, withCards)} />);

      const description = descriptionOf(
        screen.getByRole("group", { name: "Preset" }),
      );

      expect(description).toContain("large is retired");
      expect(description).toContain("Checked after you save");
    });

    it("shows no rule for a locked parameter", () => {
      render(<SectionCards section={section({}, ruled)} />);

      const locked = screen.getByRole("group", { name: "Shared bucket" });

      expect(locked.textContent).not.toContain("Checked after you save");
      expect(screen.queryByText(/bucket must not be empty/)).toBeNull();
    });

    it("shows no rule of the option when every parameter is locked", () => {
      render(
        <SectionCards
          section={section(
            {},
            {
              ...ruled,
              parameters: ruled.parameters.filter((r) => !r.claimEditable),
            },
          )}
        />,
      );

      expect(screen.queryByText(/min must not be above max/)).toBeNull();
      expect(screen.queryByText("Checked after you save")).toBeNull();
    });

    it("reports no error for a rule, because the app does not check it", async () => {
      const onChange = vi.fn();
      render(<SectionCards section={section({}, ruled)} onChange={onChange} />);
      const input = screen.getByRole("textbox", { name: "Bucket name" });

      await userEvent.clear(input);
      await userEvent.type(input, "a");

      expect(onChange.mock.lastCall![1]).toEqual([]);
      expect(input.getAttribute("aria-invalid")).toBeNull();
    });
  });

  describe("an array parameter whose allowed values are whole lists", () => {
    const messaging = [
      "arn:aws:iam::aws:policy/AmazonSQSFullAccess",
      "arn:aws:iam::aws:policy/AmazonSNSFullAccess",
    ];
    const environment: Environment = {
      apiVersion: "fleet.camunda.io/v1alpha1",
      kind: "Environment",
      metadata: { name: "dev" },
      spec: {
        sections: {
          "connectors-permissions": { allowed: ["aws-connectors-role"] },
        },
        parameters: {
          "aws-connectors-role": {
            policies: {
              claimEditable: true,
              allowed: [
                { name: "messaging", label: "Messaging", value: messaging },
                {
                  name: "storage",
                  label: "Storage",
                  value: ["arn:aws:iam::aws:policy/AmazonS3ReadOnlyAccess"],
                },
              ],
            },
          },
        },
      },
    };
    const registration = (
      parameterValues?: Record<string, unknown>,
    ): PluginRegistration => ({
      apiVersion: "plugins.camunda.io/v1alpha1",
      kind: "PluginRegistration",
      metadata: { name: "aws-connectors-role" },
      spec: {
        sections: ["connectors-permissions"],
        mode: "Optional",
        label: "Role for each cluster",
        deletionPolicies: ["Delete"],
        serviceAccount: { name: "aws", namespace: "plugins" },
        parameters: {
          type: "object",
          properties: {
            policies: {
              type: "array",
              title: "Policies",
              items: { type: "string" },
            },
          },
        },
        ...(parameterValues && { parameterValues }),
      },
    });
    const listSection = (r: PluginRegistration): SectionView =>
      section(
        {},
        {
          registration: "aws-connectors-role",
          label: "Role for each cluster",
          isDefault: true,
          parameters: claimEditable(r, environment),
        },
      );

    it("offers one choice of a named list and submits the name that the policy turns into that list", async () => {
      const onChange = vi.fn();
      const r = registration();
      render(<SectionCards section={listSection(r)} onChange={onChange} />);

      expect(screen.queryByRole("group", { name: "Policies" })).toBeNull();
      await userEvent.selectOptions(
        screen.getByRole("combobox", { name: "Policies" }),
        "Messaging",
      );

      const [selections, errors] = onChange.mock.lastCall!;
      expect(errors).toEqual([]);
      expect(selections).toEqual([
        {
          section: "connectors-permissions",
          registration: "aws-connectors-role",
          parameters: { policies: "messaging" },
        },
      ]);
      const resolved = resolve({
        environment,
        registrations: [r],
        selections,
      });
      expect(resolved).toHaveProperty("value");
      if (!("value" in resolved)) return;
      expect(
        checkAllowed({ policy: resolved.value.policy, selections }),
      ).toEqual({ value: {} });
      expect(
        JSON.stringify(resolved.value.requests?.[0].parameters?.policies),
      ).toBe(JSON.stringify(messaging));
    });

    it("preselects the choice whose list the registration value is", () => {
      render(
        <SectionCards
          section={listSection(registration({ policies: messaging }))}
        />,
      );

      const select = screen.getByRole("combobox", {
        name: "Policies",
      }) as HTMLSelectElement;
      expect(select.selectedOptions[0].textContent).toBe("Messaging");
    });
  });

  describe("an Environment default of a parameter with choices", () => {
    const environment = (value: unknown): Environment => ({
      apiVersion: "fleet.camunda.io/v1alpha1",
      kind: "Environment",
      metadata: { name: "dev" },
      spec: {
        sections: { "connectors-permissions": { allowed: ["search"] } },
        parameters: {
          search: {
            engine: {
              claimEditable: true,
              value,
              allowed: [
                { name: "fast", label: "Fast", value: "eck" },
                { name: "slow", label: "Slow", value: "other" },
              ],
            },
          },
        },
      },
    });
    const search = (list: boolean): PluginRegistration => ({
      apiVersion: "plugins.camunda.io/v1alpha1",
      kind: "PluginRegistration",
      metadata: { name: "search" },
      spec: {
        sections: ["connectors-permissions"],
        mode: "Optional",
        label: "Search",
        deletionPolicies: ["Delete"],
        serviceAccount: { name: "search", namespace: "plugins" },
        parameters: {
          type: "object",
          properties: {
            engine: list
              ? { type: "array", title: "Engine", items: { type: "string" } }
              : { type: "string", title: "Engine" },
          },
        },
      },
    });
    // The form sends no parameter for an untouched field, so the request
    // carries the default of the Environment as it is.
    const untouched = (env: Environment, registration: PluginRegistration) => {
      const onChange = vi.fn();
      render(
        <SectionCards
          section={section(
            {},
            {
              registration: "search",
              label: "Search",
              isDefault: true,
              parameters: claimEditable(registration, env),
            },
          )}
          onChange={onChange}
        />,
      );
      return onChange;
    };
    const requested = (
      env: Environment,
      registration: PluginRegistration,
      onChange: ReturnType<typeof vi.fn>,
    ) => {
      const [selections] = onChange.mock.lastCall!;
      expect(selections).toEqual([
        { section: "connectors-permissions", registration: "search" },
      ]);
      const resolved = resolve({
        environment: env,
        registrations: [registration],
        selections,
      });
      expect(resolved).toHaveProperty("value");
      if (!("value" in resolved)) return undefined;
      return resolved.value.requests?.[0].parameters?.engine;
    };
    const picked = () =>
      (screen.getByRole("combobox", { name: "Engine" }) as HTMLSelectElement)
        .selectedOptions[0]?.textContent;
    const checked = () =>
      within(screen.getByRole("group", { name: "Engine" }))
        .getAllByRole("checkbox")
        .filter((b) => b.getAttribute("aria-checked") === "true")
        .map((b) => b.getAttribute("aria-label") ?? b.textContent);

    it("preselects the choice whose value is the default", () => {
      const env = environment("eck");
      const onChange = untouched(env, search(false));
      expect(picked()).toBe("Fast");
      expect(requested(env, search(false), onChange)).toBe("eck");
    });

    it("preselects nothing when the default equals only the name of a choice", () => {
      const env = environment("fast");
      const onChange = untouched(env, search(false));
      expect(picked()).not.toBe("Fast");
      expect(picked()).not.toBe("Slow");
      expect(requested(env, search(false), onChange)).toBe("fast");
    });

    it("preselects the choices whose values a list default holds", () => {
      const env = environment(["eck"]);
      const onChange = untouched(env, search(true));
      expect(checked()).toEqual(["Fast"]);
      expect(requested(env, search(true), onChange)).toEqual(["eck"]);
    });

    it("preselects no choice for an item of a list default that equals only its name", () => {
      const env = environment(["fast", "other"]);
      const onChange = untouched(env, search(true));
      expect(checked()).toEqual(["Slow"]);
      expect(requested(env, search(true), onChange)).toEqual(["fast", "other"]);
    });

    it("sends the pick of a person that equals the preselected choices, not the default", async () => {
      const env = environment(["fast", "other"]);
      const onChange = untouched(env, search(true));
      const slow = within(
        screen.getByRole("group", { name: "Engine" }),
      ).getByRole("checkbox", { name: "Slow" });
      await userEvent.click(slow);
      await userEvent.click(slow);

      expect(checked()).toEqual(["Slow"]);
      const [selections, errors] = onChange.mock.lastCall!;
      expect(errors).toEqual([]);
      expect(selections).toEqual([
        {
          section: "connectors-permissions",
          registration: "search",
          parameters: { engine: ["slow"] },
        },
      ]);
      const resolved = resolve({
        environment: env,
        registrations: [search(true)],
        selections,
      });
      expect(resolved).toHaveProperty("value");
      if (!("value" in resolved)) return;
      expect(resolved.value.requests?.[0].parameters?.engine).toEqual([
        "other",
      ]);
    });

    it("does not block an untouched list default whose preselected choices are fewer than the minimum", () => {
      const env = environment(["eck", "fast"]);
      const atLeastTwo: PluginRegistration = {
        ...search(true),
        spec: {
          ...search(true).spec,
          parameters: {
            type: "object",
            properties: {
              engine: {
                type: "array",
                title: "Engine",
                items: { type: "string" },
                minItems: 2,
              },
            },
          },
        },
      };
      const onChange = untouched(env, atLeastTwo);

      expect(checked()).toEqual(["Fast"]);
      expect(screen.queryByText("Choose at least 2")).toBeNull();
      const [, errors] = onChange.mock.lastCall!;
      expect(errors).toEqual([]);
      expect(requested(env, atLeastTwo, onChange)).toEqual(["eck", "fast"]);
    });
  });

  describe("a required parameter that the Environment gives a value", () => {
    const environment = (owner?: string): Environment => ({
      apiVersion: "fleet.camunda.io/v1alpha1",
      kind: "Environment",
      metadata: { name: "dev" },
      spec: {
        sections: { "connectors-permissions": { allowed: ["store"] } },
        parameters: {
          store: {
            owner: { claimEditable: true, ...(owner && { value: owner }) },
          },
        },
      },
    });
    const store: PluginRegistration = {
      apiVersion: "plugins.camunda.io/v1alpha1",
      kind: "PluginRegistration",
      metadata: { name: "store" },
      spec: {
        sections: ["connectors-permissions"],
        mode: "Optional",
        label: "Store",
        deletionPolicies: ["Delete"],
        serviceAccount: { name: "store", namespace: "plugins" },
        parameters: {
          type: "object",
          required: ["owner"],
          properties: { owner: { type: "string", title: "Owner" } },
        },
      },
    };
    const storeSection = (env: Environment): SectionView =>
      section(
        {},
        {
          registration: "store",
          label: "Store",
          isDefault: true,
          parameters: claimEditable(store, env),
        },
      );

    it("sends no value after a clear, and the request gets the value of the Environment and passes", async () => {
      const onChange = vi.fn();
      const env = environment("platform-team");
      render(<SectionCards section={storeSection(env)} onChange={onChange} />);
      await userEvent.clear(screen.getByRole("textbox", { name: "Owner" }));

      expect(
        screen.getByRole("textbox", {
          name: "Owner",
          description: "No value. The inherited value applies.",
        }),
      ).toBeTruthy();
      const [selections, errors] = onChange.mock.lastCall!;
      expect(errors).toEqual([]);
      expect(selections).toEqual([
        { section: "connectors-permissions", registration: "store" },
      ]);
      const resolved = resolve({
        environment: env,
        registrations: [store],
        selections,
      });
      expect(resolved).toHaveProperty("value");
      if (!("value" in resolved)) return;
      expect(
        checkAllowed({ policy: resolved.value.policy, selections }),
      ).toEqual({ value: {} });
      const parameters = resolved.value.requests?.[0].parameters ?? {};
      expect(parameters).toEqual({ owner: "platform-team" });
      expect(requestSchemaErrors(store, parameters, {})).toEqual({
        whole: true,
        errors: [],
      });
    });

    it("stays required after a clear when the Environment gives no value", async () => {
      const onChange = vi.fn();
      render(
        <SectionCards
          section={storeSection(environment())}
          onChange={onChange}
        />,
      );
      const owner = screen.getByRole("textbox", { name: "Owner" });
      await userEvent.type(owner, "me");
      await userEvent.clear(owner);

      expect(
        screen.getByRole("textbox", {
          name: "Owner",
          description: "is required",
        }),
      ).toBeTruthy();
      expect(onChange.mock.lastCall![1]).toEqual([
        { path: "store/owner", message: "is required" },
      ]);
    });
  });
});

describe("SectionCards of a built-in database server", () => {
  const server: OptionView = {
    registration: "database-server",
    label: "New PostgreSQL server",
    isDefault: true,
    parameters: [
      { name: "class", label: "Class", claimEditable: true },
      {
        name: "size",
        label: "Size",
        claimEditable: false,
        summary: "2 fields",
      },
      {
        name: "storageSize",
        label: "Storage size",
        claimEditable: false,
        summary: "20Gi",
      },
      {
        name: "overrides",
        label: "Overrides",
        schema: { type: "object" },
        claimEditable: true,
      },
    ],
    choices: {
      parameter: "class",
      items: [
        {
          name: "cloudnative-pg",
          specs: [
            { label: "Controller", value: "camunda.io/cloudnative-pg" },
            { label: "State", value: "Accepted" },
          ],
        },
        {
          name: "other",
          specs: [{ label: "Controller", value: "example.com/other" }],
        },
        {
          name: "managed",
          specs: [
            { label: "Controller", value: "example.com/managed-postgres" },
            { label: "State", value: "No controller accepted the class" },
          ],
        },
        {
          name: "aws",
          specs: [{ label: "Controller", value: "example.com/rds" }],
        },
      ],
    },
    serverSize: {
      parameter: "overrides",
      classParameter: "class",
      retention: true,
      environment: {
        size: { resources: { requests: { cpu: "2", memory: "4Gi" } } },
        storageSize: "20Gi",
      },
      covers: ["size", "storageSize"],
      offers: {
        "cloudnative-pg": [
          {
            name: "small",
            description: "For development.",
            size: { resources: { requests: { cpu: "1", memory: "2Gi" } } },
          },
          {
            name: "large",
            description: "For production.",
            size: { resources: { requests: { cpu: "4", memory: "16Gi" } } },
          },
          {
            name: "broken",
            size: {
              resources: { requests: { cpu: "2" }, limits: { cpu: "1" } },
            },
          },
        ],
        other: [
          {
            name: "medium",
            size: { resources: { requests: { cpu: "2", memory: "8Gi" } } },
          },
        ],
        managed: [],
        aws: [{ name: "db", size: { instanceClass: "db.t4g.medium" } }],
      },
    },
  };
  const storage = (option: OptionView = server): SectionView => ({
    name: "secondary-storage",
    label: "Secondary storage",
    selection: "One",
    required: true,
    options: [option],
  });
  const last = (onChange: ReturnType<typeof vi.fn>) =>
    onChange.mock.calls.at(-1)?.[0];
  const pickClass = (name: string) =>
    userEvent.click(screen.getByRole("radio", { name: new RegExp(name) }));
  const offers = () =>
    screen.getByRole("group", { name: "Size offers of the class" });

  it("offers the size offers of the picked class and copies the values of the picked offer", async () => {
    const onChange = vi.fn();
    render(<SectionCards section={storage()} onChange={onChange} />);
    await pickClass("cloudnative-pg");
    await userEvent.click(
      within(offers()).getByRole("radio", { name: /large/ }),
    );
    expect(screen.queryByLabelText("CPU request")).toBeNull();
    await userEvent.type(screen.getByLabelText("Storage size"), "30Gi");
    expect(last(onChange)).toEqual([
      {
        section: "secondary-storage",
        registration: "database-server",
        parameters: {
          class: "cloudnative-pg",
          overrides: {
            size: { resources: { requests: { cpu: "4", memory: "16Gi" } } },
            storageSize: "30Gi",
          },
        },
      },
    ]);
  });

  it("names the retention in the note of the empty fields when the option has it", async () => {
    render(<SectionCards section={storage()} />);
    await pickClass("cloudnative-pg");
    expect(
      screen.getByText(
        /An empty storage size, number of instances, or retention takes the value of the environment\./,
      ),
    ).toBeTruthy();
  });

  it("names only the fields that the option shows in the note of the empty fields", async () => {
    render(
      <SectionCards
        section={storage({
          ...server,
          serverSize: { ...server.serverSize!, retention: false },
        })}
      />,
    );
    await pickClass("cloudnative-pg");
    expect(
      screen.getByText(
        /An empty storage size or number of instances takes the value of the environment\./,
      ),
    ).toBeTruthy();
    expect(screen.queryByText(/retention/)).toBeNull();
  });

  it("shows the facts of the size of the environment on its card", async () => {
    render(<SectionCards section={storage()} />);
    await pickClass("cloudnative-pg");
    const card = within(offers())
      .getByRole("radio", { name: /The size of the environment/ })
      .closest("label")!;
    expect(card.textContent).toContain("CPU2");
    expect(card.textContent).toContain("Memory4Gi");
  });

  it("shows an offer that the operator refuses as not available, with the reason", async () => {
    render(<SectionCards section={storage()} />);
    await pickClass("cloudnative-pg");
    const broken = within(offers()).getByRole("radio", { name: /broken/ });
    expect(broken).toHaveProperty("disabled", true);
    expect(broken.closest("label")!.textContent).toContain(
      "Not available: The CPU limit 1 is less than the CPU request 2.",
    );
  });

  it("removes the size of an offer when the class changes, and keeps the other values", async () => {
    const onChange = vi.fn();
    render(<SectionCards section={storage()} onChange={onChange} />);
    await pickClass("cloudnative-pg");
    await userEvent.click(
      within(offers()).getByRole("radio", { name: /large/ }),
    );
    await userEvent.type(screen.getByLabelText("Storage size"), "30Gi");
    await pickClass("other");
    expect(
      within(offers()).getByRole("radio", {
        name: /The size of the environment/,
      }),
    ).toHaveProperty("checked", true);
    expect(last(onChange)[0].parameters).toEqual({
      class: "other",
      overrides: { storageSize: "30Gi" },
    });
  });

  it("removes a size of the free fields when the class changes to one with offers", async () => {
    const onChange = vi.fn();
    render(<SectionCards section={storage()} onChange={onChange} />);
    await pickClass("managed");
    await userEvent.clear(screen.getByLabelText("CPU request"));
    await userEvent.type(screen.getByLabelText("CPU request"), "3");
    expect(last(onChange)[0].parameters.overrides).toEqual({
      size: { resources: { requests: { cpu: "3", memory: "4Gi" } } },
    });
    await pickClass("cloudnative-pg");
    expect(last(onChange)[0].parameters).toEqual({ class: "cloudnative-pg" });
  });

  it("shows an offer of an instance class only as picked once it is picked", async () => {
    const onChange = vi.fn();
    render(<SectionCards section={storage()} onChange={onChange} />);
    await pickClass("aws");
    const db = within(offers()).getByRole("radio", { name: /db/ });
    await userEvent.click(db);
    expect(db).toHaveProperty("checked", true);
    expect(last(onChange)[0].parameters.overrides).toEqual({
      size: { instanceClass: "db.t4g.medium" },
    });
  });

  it("starts the free fields at the size of the environment and writes the complete size with a change", async () => {
    const onChange = vi.fn();
    render(<SectionCards section={storage()} onChange={onChange} />);
    await pickClass("managed");
    expect(
      (screen.getByLabelText("Memory request") as HTMLInputElement).value,
    ).toBe("4Gi");
    await userEvent.type(
      screen.getByLabelText("Instance class"),
      "db.r6g.large",
    );
    expect(last(onChange)[0].parameters.overrides).toEqual({
      size: {
        resources: { requests: { cpu: "2", memory: "4Gi" } },
        instanceClass: "db.r6g.large",
      },
    });
  });

  it("writes no size while the free fields hold the size of the environment", async () => {
    const onChange = vi.fn();
    render(<SectionCards section={storage()} onChange={onChange} />);
    await pickClass("managed");
    await userEvent.type(screen.getByLabelText("CPU limit"), "4");
    await userEvent.clear(screen.getByLabelText("CPU limit"));
    expect(last(onChange)[0].parameters).toEqual({ class: "managed" });
  });

  it("shows the value of the environment under each field, and hides the locked rows that the fields cover", async () => {
    render(<SectionCards section={storage()} />);
    await pickClass("managed");
    expect(screen.getAllByLabelText("Storage size")).toHaveLength(1);
    expect(screen.queryByText("Set by your admin")).toBeNull();
    const storageSize = screen.getByLabelText("Storage size");
    expect(
      document.getElementById(
        storageSize.getAttribute("aria-describedby")!.split(" ").at(-1)!,
      )?.textContent,
    ).toBe("Environment: 20Gi");
    expect(
      screen.getByLabelText("Instances").getAttribute("aria-describedby"),
    ).toBeTruthy();
    expect(
      within(screen.getByLabelText("CPU limit").parentElement!).getByText(
        "Environment: not set",
      ),
    ).toBeTruthy();
  });

  it("names a value that the operator refuses on its own field", async () => {
    const onChange = vi.fn();
    render(<SectionCards section={storage()} onChange={onChange} />);
    await pickClass("managed");
    await userEvent.type(screen.getByLabelText("Instances"), "0");
    await userEvent.type(screen.getByLabelText("CPU limit"), "1");
    const instances = screen.getByLabelText("Instances");
    expect(instances.getAttribute("aria-invalid")).toBe("true");
    expect(
      screen.getByText(
        "The number of instances is a whole number from 1 to 2147483647.",
      ),
    ).toBeTruthy();
    expect(
      screen.getByLabelText("CPU limit").getAttribute("aria-invalid"),
    ).toBe("true");
    expect(
      screen.getByText("The CPU limit 1 is less than the CPU request 2."),
    ).toBeTruthy();
    const errors = onChange.mock.calls.at(-1)?.[1] as { path: string }[];
    expect(errors.map((e) => e.path)).toEqual([
      "database-server/overrides.cpuLimit",
      "database-server/overrides.instances",
    ]);
  });

  it("offers the size offers of a class that the environment fixes", () => {
    const locked: OptionView = {
      ...server,
      parameters: [
        {
          name: "class",
          label: "Class",
          claimEditable: false,
          summary: "cloudnative-pg",
        },
        ...server.parameters.slice(1),
      ],
      choices: undefined,
      serverSize: { ...server.serverSize!, lockedClass: "cloudnative-pg" },
    };
    render(<SectionCards section={storage(locked)} />);
    expect(within(offers()).getByRole("radio", { name: /large/ })).toBeTruthy();
  });

  const stored = (overrides: object) => [
    {
      section: "secondary-storage",
      registration: "database-server",
      parameters: { class: "cloudnative-pg", overrides },
    },
  ];

  it("shows a stored size that is no offer as the checked choice Current size, with its facts", () => {
    render(
      <SectionCards
        section={storage()}
        defaultValue={stored({
          size: { resources: { requests: { cpu: "3" } } },
        })}
      />,
    );
    const current = within(offers()).getByRole("radio", {
      name: /Current size/,
    });
    expect(current).toHaveProperty("checked", true);
    expect(current.closest("label")!.textContent).toContain("CPU3");
    expect(
      within(offers()).getByRole("radio", {
        name: /The size of the environment/,
      }),
    ).toHaveProperty("checked", false);
  });

  it("names each problem of a stored size that breaks a rule, and a pick of an offer removes it", async () => {
    const onChange = vi.fn();
    render(
      <SectionCards
        section={storage()}
        defaultValue={stored({
          size: { resources: { requests: { cpu: "2" }, limits: { cpu: "1" } } },
        })}
        onChange={onChange}
      />,
    );
    const problem = screen.getByText(
      "The CPU limit 1 is less than the CPU request 2.",
    );
    expect(offers().getAttribute("aria-describedby")).toContain(problem.id);
    await userEvent.click(
      within(offers()).getByRole("radio", { name: /small/ }),
    );
    expect(
      screen.queryByText("The CPU limit 1 is less than the CPU request 2."),
    ).toBeNull();
    expect(onChange.mock.calls.at(-1)?.[1]).toEqual([]);
  });

  it("keeps a cleared size field empty while the size of the environment applies, and writes what is typed next", async () => {
    const onChange = vi.fn();
    const oneClass: OptionView = {
      ...server,
      serverSize: {
        ...server.serverSize!,
        environment: { size: { instanceClass: "db.t4g.large" } },
      },
    };
    render(<SectionCards section={storage(oneClass)} onChange={onChange} />);
    await pickClass("managed");
    const field = screen.getByLabelText("Instance class") as HTMLInputElement;
    expect(field.value).toBe("db.t4g.large");
    await userEvent.clear(field);
    expect(field.value).toBe("");
    expect(
      screen.getByText("The size of the environment applies."),
    ).toBeTruthy();
    expect(last(onChange)[0].parameters).toEqual({ class: "managed" });
    await userEvent.type(field, "db.r6g");
    expect(field.value).toBe("db.r6g");
    expect(last(onChange)[0].parameters.overrides).toEqual({
      size: { instanceClass: "db.r6g" },
    });
  });

  it("shows one input for a value whose row the claim can also edit, with the value of the claim under it", async () => {
    const editable: OptionView = {
      ...server,
      parameters: server.parameters.map((r) =>
        r.name === "storageSize"
          ? { name: "storageSize", label: "Storage size", claimEditable: true }
          : r,
      ),
    };
    render(
      <SectionCards
        section={storage(editable)}
        defaultValue={[
          {
            section: "secondary-storage",
            registration: "database-server",
            parameters: { class: "managed", storageSize: "50Gi" },
          },
        ]}
      />,
    );
    const inputs = screen.getAllByLabelText("Storage size");
    expect(inputs).toHaveLength(1);
    expect(
      within(inputs[0].parentElement!).getByText("Environment: 50Gi"),
    ).toBeTruthy();
  });

  describe("when no storage size applies", () => {
    const WARNING =
      "No storage size applies. A class that runs the server in pods needs one, and the server does not become ready without it.";
    const without = (registration: string): OptionView => ({
      ...server,
      registration,
      serverSize: {
        ...server.serverSize!,
        environment: { size: server.serverSize!.environment.size },
      },
    });

    it.each(["database-server", "search-server"])(
      "warns on a %s, adds no field error",
      async (registration) => {
        render(<SectionCards section={storage(without(registration))} />);
        await pickClass("managed");
        const warning = screen.getByText(WARNING);
        expect(warning.className).toContain("text-warn");
        expect(warning.className).not.toContain("text-bad");
        expect(
          screen.getByLabelText("Storage size").getAttribute("aria-invalid"),
        ).toBeNull();
      },
    );

    it("does not warn when the environment gives a storage size", async () => {
      render(<SectionCards section={storage()} />);
      await pickClass("managed");
      expect(screen.queryByText(WARNING)).toBeNull();
    });

    it("does not warn when the field holds a storage size, and warns again when it is cleared", async () => {
      render(<SectionCards section={storage(without("database-server"))} />);
      await pickClass("managed");
      await userEvent.type(screen.getByLabelText("Storage size"), "30Gi");
      expect(screen.queryByText(WARNING)).toBeNull();
      await userEvent.clear(screen.getByLabelText("Storage size"));
      expect(screen.getByText(WARNING)).toBeTruthy();
    });

    it("keeps a status region while the warning is hidden, so a screen reader announces the warning when it shows", async () => {
      render(<SectionCards section={storage(without("database-server"))} />);
      await pickClass("managed");
      await userEvent.type(screen.getByLabelText("Storage size"), "30Gi");
      const region = screen.getByRole("status");
      expect(region.textContent).toBe("");
      await userEvent.clear(screen.getByLabelText("Storage size"));
      expect(screen.getByRole("status")).toBe(region);
      expect(region.textContent).toBe(WARNING);
    });
  });

  it("has no retention field without retention", async () => {
    render(
      <SectionCards
        section={storage({
          ...server,
          serverSize: { ...server.serverSize!, retention: false },
        })}
      />,
    );
    await pickClass("managed");
    expect(screen.queryByLabelText("Retention in days")).toBeNull();
  });
});
