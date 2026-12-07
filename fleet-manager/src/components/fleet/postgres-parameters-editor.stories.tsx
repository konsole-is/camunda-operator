import type { Meta, StoryObj } from "@storybook/nextjs-vite";
import { useState } from "react";
import { fn } from "storybook/test";
import type { ParameterRow } from "@/lib/databaseservers/parameters";
import { PostgresParametersEditor } from "./postgres-parameters-editor";

const meta = {
  title: "fleet/PostgresParametersEditor",
  component: PostgresParametersEditor,
  args: { rows: [], onChange: fn() },
  render: function Render(args) {
    const [rows, setRows] = useState<ParameterRow[]>([...args.rows]);
    return (
      <PostgresParametersEditor
        {...args}
        rows={rows}
        onChange={(next) => {
          setRows(next);
          args.onChange(next);
        }}
      />
    );
  },
} satisfies Meta<typeof PostgresParametersEditor>;
export default meta;
type Story = StoryObj<typeof meta>;

export const Empty: Story = { name: "No parameters" };

export const Set: Story = {
  name: "Parameters",
  args: {
    rows: [
      { name: "max_connections", value: "200" },
      { name: "pg_stat_statements.max", value: "10000" },
      { name: "work_mem", value: "16MB" },
    ],
  },
};

export const Refused: Story = {
  name: "Refused rows",
  args: {
    rows: [
      { name: "wal_level", value: "minimal" },
      { name: "PORT", value: "5433" },
      { name: "cnpg.x", value: "1" },
      { name: "log_line_prefix", value: "a\nb" },
      { name: "work_mem", value: "16MB" },
      { name: "work_mem", value: "32MB" },
    ],
  },
};
