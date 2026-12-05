// @vitest-environment jsdom
import {
  cleanup,
  fireEvent,
  render,
  screen,
  within,
} from "@testing-library/react";
import { useState } from "react";
import { afterEach, describe, expect, it, vi } from "vitest";
import type { ParameterRow } from "@/lib/databaseservers/parameters";
import { PostgresParametersEditor } from "./postgres-parameters-editor";

afterEach(cleanup);

function Host({
  start,
  onChange,
}: {
  start: ParameterRow[];
  onChange: (rows: ParameterRow[]) => void;
}) {
  const [rows, setRows] = useState(start);
  return (
    <PostgresParametersEditor
      rows={rows}
      onChange={(next) => {
        setRows(next);
        onChange(next);
      }}
    />
  );
}

const row = (n: number) =>
  screen.getByRole("group", { name: `Parameter ${n}` });

describe("PostgresParametersEditor", () => {
  it("adds a row and gives every row to onChange", () => {
    const onChange = vi.fn();
    render(<Host start={[]} onChange={onChange} />);
    expect(screen.getByText("No parameters.")).toBeTruthy();

    fireEvent.click(screen.getByRole("button", { name: "Add a parameter" }));
    fireEvent.change(within(row(1)).getByLabelText("Name"), {
      target: { value: "work_mem" },
    });
    fireEvent.change(within(row(1)).getByLabelText("Value"), {
      target: { value: "16MB" },
    });

    expect(onChange).toHaveBeenLastCalledWith([
      { name: "work_mem", value: "16MB" },
    ]);
    expect(within(row(1)).queryByText(/./, { selector: "p" })).toBeNull();
  });

  it("removes a row and keeps the values of the rows below it", () => {
    const onChange = vi.fn();
    render(
      <Host
        start={[
          { name: "work_mem", value: "16MB" },
          { name: "max_connections", value: "200" },
        ]}
        onChange={onChange}
      />,
    );

    fireEvent.click(screen.getByRole("button", { name: "Remove parameter 1" }));

    expect(onChange).toHaveBeenLastCalledWith([
      { name: "max_connections", value: "200" },
    ]);
    expect(
      (within(row(1)).getByLabelText("Name") as HTMLInputElement).value,
    ).toBe("max_connections");
  });

  it("gives an empty list when the last row goes", () => {
    const onChange = vi.fn();
    render(
      <Host
        start={[{ name: "work_mem", value: "16MB" }]}
        onChange={onChange}
      />,
    );

    fireEvent.click(screen.getByRole("button", { name: "Remove parameter 1" }));

    expect(onChange).toHaveBeenLastCalledWith([]);
  });

  it("shows the error of a refused row under the row and marks its inputs", () => {
    render(
      <Host
        start={[{ name: "wal_level", value: "minimal" }]}
        onChange={vi.fn()}
      />,
    );

    const name = within(row(1)).getByLabelText("Name");
    expect(name.getAttribute("aria-invalid")).toBe("true");
    const error = within(row(1)).getByText(
      "Parameter wal_level belongs to the operator or the provider and cannot be set.",
    );
    expect(name.getAttribute("aria-describedby")).toBe(error.id);
  });

  it("shows a name in two rows under the rows", () => {
    render(
      <Host
        start={[
          { name: "work_mem", value: "16MB" },
          { name: "work_mem", value: "32MB" },
        ]}
        onChange={vi.fn()}
      />,
    );

    expect(screen.getByRole("alert").textContent).toBe(
      "The parameter work_mem is set twice.",
    );
  });
});
