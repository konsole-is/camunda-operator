import type { Decorator, Meta, StoryObj } from "@storybook/nextjs-vite";
import { expect, fn, userEvent, within } from "storybook/test";
import type { OptionView, SectionView } from "@/lib/policy/types";
import { SectionCards } from "./section-cards";

const backupStorage: SectionView = {
  name: "backup-storage",
  label: "Backup storage",
  description: "Where the backups of the cluster go.",
  selection: "One",
  emptyOptionLabel: "No backups",
  required: false,
  options: [
    {
      registration: "aws-s3",
      label: "New S3 bucket",
      description: "A bucket for this cluster, deleted with the claim.",
      isDefault: false,
      parameters: [
        {
          name: "bucketName",
          label: "Bucket name",
          claimEditable: false,
          summary: "team-orders-orders-backups",
          note: "Named <namespace>-<claim>-backups",
        },
        {
          name: "retentionDays",
          label: "Retention in days",
          schema: { type: "integer", minimum: 1, maximum: 365 },
          claimEditable: true,
          value: 30,
        },
      ],
    },
    {
      registration: "existing-object-storage",
      label: "Existing bucket",
      description: "An ObjectStorageConfig of the namespace.",
      isDefault: true,
      parameters: [],
    },
  ],
};

const connectorsPermissions: SectionView = {
  name: "connectors-permissions",
  label: "Connectors permissions",
  selection: "One",
  emptyOptionLabel: "No cloud permissions",
  required: false,
  options: [
    {
      registration: "aws-connectors-role",
      label: "Role for each cluster",
      isDefault: true,
      parameters: [
        {
          name: "policies",
          label: "Policies",
          schema: { type: "array", items: { type: "string" } },
          claimEditable: true,
          allowed: [
            { name: "sqs", label: "SQS access" },
            { name: "s3", label: "S3 read" },
            { name: "sns", label: "SNS publish" },
          ],
          value: ["s3"],
        },
        {
          name: "boundaryPolicies",
          label: "Admin policies",
          claimEditable: false,
          summary: "3 policies",
        },
      ],
    },
  ],
};

const meta = {
  title: "fleet/SectionCards",
  component: SectionCards,
  args: { section: backupStorage, onChange: fn() },
} satisfies Meta<typeof SectionCards>;
export default meta;
type Story = StoryObj<typeof meta>;

export const DefaultAndEmptyOption: Story = {
  name: "Default and empty option",
};

export const RequiredSection: Story = {
  name: "Required section",
  args: { section: { ...backupStorage, required: true } },
};

export const AllowedCheckboxes: Story = {
  name: "Allowed checkboxes",
  args: { section: connectorsPermissions },
};

export const AllowedSelect: Story = {
  name: "Allowed select",
  args: {
    section: {
      ...connectorsPermissions,
      options: [
        {
          registration: "gcp-pubsub",
          label: "Pub/Sub topics",
          isDefault: true,
          parameters: [
            {
              name: "access",
              label: "Topic access",
              schema: { type: "string" },
              claimEditable: true,
              allowed: [
                { name: "publish", label: "Publish to the team topics" },
                { name: "subscribe", label: "Subscribe to the team topics" },
              ],
            },
          ],
        },
      ],
    },
  },
};

export const MapParameter: Story = {
  name: "Map parameter",
  args: {
    section: {
      ...backupStorage,
      options: [
        {
          registration: "aws-s3",
          label: "New S3 bucket",
          description: "A bucket for this cluster, deleted with the claim.",
          isDefault: true,
          parameters: [
            {
              name: "tags",
              label: "Bucket tags",
              schema: {
                type: "object",
                additionalProperties: { type: "string" },
              },
              claimEditable: true,
              value: { team: "orders", "cost-center": "4711" },
            },
          ],
        },
      ],
    },
  },
};

export const OptionThatNeedsAnInput: Story = {
  name: "Option that needs an input",
  args: {
    section: {
      name: "volume-encryption",
      label: "Volume encryption",
      selection: "One",
      emptyOptionLabel: "Unencrypted volumes",
      required: false,
      options: [
        {
          registration: "aws-ebs",
          label: "Encrypted volumes",
          isDefault: false,
          disabledReason: "Needs an encryption key",
          parameters: [],
        },
      ],
    },
  },
};

export const ElasticsearchPresetCards: Story = {
  name: "Elasticsearch preset cards",
  args: {
    section: {
      name: "secondary-storage",
      label: "Secondary storage",
      selection: "One",
      required: true,
      options: [
        {
          registration: "elasticsearch",
          label: "New Elasticsearch",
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
              {
                name: "small",
                specs: [
                  { label: "Version", value: "8.19" },
                  { label: "Nodes", value: "1" },
                  { label: "Memory", value: "2 GiB" },
                ],
              },
              {
                name: "large",
                specs: [
                  { label: "Version", value: "8.19" },
                  { label: "Nodes", value: "3" },
                  { label: "Memory", value: "8 GiB" },
                ],
              },
            ],
          },
        },
        {
          registration: "existing-search",
          label: "Existing storage",
          isDefault: false,
          parameters: [],
        },
      ],
    },
  },
};

export const ParameterRules: Story = {
  name: "Parameter rules",
  args: {
    section: {
      name: "team-storage",
      label: "Team storage",
      selection: "One",
      required: true,
      options: [
        {
          registration: "team-bucket",
          label: "Team bucket",
          description: "A bucket that the team shares.",
          isDefault: true,
          schema: {
            type: "object",
            "x-kubernetes-validations": [
              {
                rule: "self.minSizeGi <= self.maxSizeGi",
                message: "The minimum size must not be above the maximum size",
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
                    message: "The name must start with team-",
                  },
                ],
              },
              claimEditable: true,
              value: "team-orders",
            },
            {
              name: "maxSizeGi",
              label: "Maximum size in GiB",
              schema: {
                type: "integer",
                "x-kubernetes-validations": [{ rule: "self % 10 == 0" }],
              },
              claimEditable: true,
              value: 50,
            },
            {
              name: "minSizeGi",
              label: "Minimum size in GiB",
              schema: { type: "integer" },
              claimEditable: true,
              value: 10,
            },
          ],
        },
      ],
    },
  },
};

export const RequiredParameterOverInherited: Story = {
  name: "Required parameter over an inherited value",
  args: {
    section: {
      ...backupStorage,
      options: [
        {
          registration: "aws-s3",
          label: "New S3 bucket",
          description: "A bucket for this cluster, deleted with the claim.",
          isDefault: true,
          parameters: [
            {
              name: "owner",
              label: "Owner",
              schema: { type: "string" },
              required: true,
              claimEditable: true,
              value: "platform-team",
            },
          ],
        },
      ],
    },
  },
  play: async ({ canvasElement }) => {
    const canvas = within(canvasElement);
    await userEvent.clear(canvas.getByRole("textbox", { name: "Owner" }));
    await expect(
      canvas.getByText("No value. The inherited value applies."),
    ).toBeVisible();
  },
};

const databaseServer: OptionView = {
  registration: "database-server",
  label: "New PostgreSQL server",
  isDefault: true,
  parameters: [
    { name: "class", label: "Class", claimEditable: true },
    { name: "size", label: "Size", claimEditable: false, summary: "2 fields" },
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

export const DatabaseServerClassAndSize: Story = {
  name: "Database server class and size",
  args: {
    section: {
      name: "secondary-storage",
      label: "Secondary storage",
      selection: "One",
      required: true,
      options: [databaseServer],
    },
    defaultValue: [
      {
        section: "secondary-storage",
        registration: "database-server",
        parameters: { class: "cloudnative-pg" },
      },
    ],
  },
};

export const DatabaseServerClassWithoutSizeOffers: Story = {
  name: "Database server class without size offers",
  args: {
    section: {
      name: "secondary-storage",
      label: "Secondary storage",
      selection: "One",
      required: true,
      options: [databaseServer],
    },
    defaultValue: [
      {
        section: "secondary-storage",
        registration: "database-server",
        parameters: { class: "managed" },
      },
    ],
  },
};

const searchServer: OptionView = {
  registration: "search-server",
  label: "New search server",
  isDefault: true,
  parameters: [
    { name: "class", label: "Class", claimEditable: true },
    {
      name: "engine",
      label: "Engine",
      claimEditable: false,
      summary: "elasticsearch",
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
        name: "eck",
        specs: [
          { label: "Controller", value: "camunda.io/eck" },
          { label: "State", value: "Accepted" },
        ],
      },
      {
        name: "search-small",
        specs: [
          { label: "Controller", value: "camunda.io/eck" },
          { label: "State", value: "Accepted" },
        ],
      },
    ],
  },
  serverSize: {
    parameter: "overrides",
    classParameter: "class",
    retention: false,
    environment: {},
    covers: ["size", "instances", "storageSize"],
    offers: {
      eck: [],
      "search-small": [
        {
          name: "small",
          size: { resources: { requests: { cpu: "500m", memory: "1Gi" } } },
        },
      ],
    },
  },
};

// Two option cards share this width, as in a column of the create flow.
const optionColumn: Decorator = (Story) => (
  <div style={{ maxWidth: 680 }}>
    <Story />
  </div>
);

const LONG_CLASS = "production.search.europe.platform.example.com";
const LONG_OFFER = "productionmemoryoptimizedextralarge";

function withLongNames(option: OptionView, picked: string): OptionView {
  const { choices, serverSize } = option;
  if (!choices || !serverSize) return option;
  return {
    ...option,
    choices: {
      ...choices,
      items: [
        ...choices.items,
        { name: LONG_CLASS, specs: [{ label: "State", value: "Accepted" }] },
      ],
    },
    serverSize: {
      ...serverSize,
      offers: {
        ...serverSize.offers,
        [picked]: [
          ...(serverSize.offers[picked] ?? []),
          {
            name: LONG_OFFER,
            size: { resources: { requests: { cpu: "8", memory: "64Gi" } } },
          },
        ],
      },
    },
  };
}

async function expectCardsKeepTheirText(canvasElement: HTMLElement) {
  const canvas = within(canvasElement);
  const classes = canvas.getByRole("group", { name: "Class" });
  const size = canvas.getByRole("group", { name: "Server size" });
  const offers = within(size).getByRole("group", {
    name: "Size offers of the class",
  });
  for (const [group, outer] of [
    [classes, classes],
    [offers, size],
  ]) {
    const cards = group.querySelectorAll(":scope > div > label");
    await expect(cards.length).toBeGreaterThan(0);
    const right = outer.getBoundingClientRect().right;
    for (const card of cards) {
      await expect(card.getBoundingClientRect().right).toBeLessThanOrEqual(
        right,
      );
      await expect(card.scrollWidth).toBeLessThanOrEqual(card.clientWidth);
    }
  }
}

export const SearchServerClassesInAColumn: Story = {
  name: "Search server classes in a column",
  decorators: [optionColumn],
  args: {
    section: {
      name: "secondary-storage",
      label: "Secondary storage",
      selection: "One",
      required: true,
      options: [withLongNames(searchServer, "search-small")],
    },
    defaultValue: [
      {
        section: "secondary-storage",
        registration: "search-server",
        parameters: { class: "search-small" },
      },
    ],
  },
  play: ({ canvasElement }) => expectCardsKeepTheirText(canvasElement),
};

export const DatabaseServerClassesInAColumn: Story = {
  name: "Database server classes in a column",
  decorators: [optionColumn],
  args: {
    section: {
      name: "secondary-storage",
      label: "Secondary storage",
      selection: "One",
      required: true,
      options: [withLongNames(databaseServer, "cloudnative-pg")],
    },
    defaultValue: [
      {
        section: "secondary-storage",
        registration: "database-server",
        parameters: { class: "cloudnative-pg" },
      },
    ],
  },
  play: ({ canvasElement }) => expectCardsKeepTheirText(canvasElement),
};
