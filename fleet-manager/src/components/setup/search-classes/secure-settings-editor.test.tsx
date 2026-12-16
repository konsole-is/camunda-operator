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
import type { ValidationError } from "@/lib/schema";
import type { SecureSettingsRow } from "./eck-settings-draft";
import { SecureSettingsEditor } from "./secure-settings-editor";

afterEach(cleanup);

function Host({
  start,
  errors = [],
  onChange,
}: {
  start: SecureSettingsRow[];
  errors?: ValidationError[];
  onChange: (rows: SecureSettingsRow[]) => void;
}) {
  const [rows, setRows] = useState(start);
  return (
    <SecureSettingsEditor
      label="Keystore Secrets"
      rows={rows}
      errors={errors}
      onChange={(next) => {
        setRows(next);
        onChange(next);
      }}
    />
  );
}

const row = (n: number) => screen.getByRole("group", { name: `Secret ${n}` });

describe("SecureSettingsEditor", () => {
  it("adds a Secret with an entry and gives every row to onChange", () => {
    const onChange = vi.fn();
    render(<Host start={[]} onChange={onChange} />);
    expect(screen.getByText("No keystore Secret.")).toBeTruthy();

    fireEvent.click(screen.getByRole("button", { name: "Add a Secret" }));
    fireEvent.change(within(row(1)).getByLabelText("Name of the Secret"), {
      target: { value: "s3" },
    });
    fireEvent.click(
      within(row(1)).getByRole("button", { name: "Add an entry" }),
    );
    fireEvent.change(within(row(1)).getByLabelText("Key in the Secret"), {
      target: { value: "access-key" },
    });
    fireEvent.change(within(row(1)).getByLabelText("Keystore entry"), {
      target: { value: "s3.client.default.access_key" },
    });

    expect(onChange).toHaveBeenLastCalledWith([
      {
        secretName: "s3",
        entries: { "access-key": "s3.client.default.access_key" },
      },
    ]);
  });

  it("removes a Secret and keeps the entries of the Secret below it", () => {
    const onChange = vi.fn();
    render(
      <Host
        start={[
          { secretName: "s3", entries: { a: "s3.a" } },
          { secretName: "gcs", entries: { b: "gcs.b" } },
        ]}
        onChange={onChange}
      />,
    );
    fireEvent.click(screen.getByRole("button", { name: "Remove Secret 1" }));
    expect(onChange).toHaveBeenLastCalledWith([
      { secretName: "gcs", entries: { b: "gcs.b" } },
    ]);
    expect(
      (within(row(1)).getByLabelText("Keystore entry") as HTMLInputElement)
        .value,
    ).toBe("gcs.b");
  });

  it("shows the error of each row under its row", () => {
    render(
      <Host
        start={[{ secretName: "", entries: { k: "" } }]}
        errors={[
          { path: "0.secretName", message: "Enter the name of the Secret." },
          {
            path: "0.entries",
            message: "Enter the keystore entry of each key.",
          },
        ]}
        onChange={vi.fn()}
      />,
    );
    expect(
      within(row(1)).getByText("Enter the name of the Secret."),
    ).toBeTruthy();
    expect(
      within(row(1)).getByText("Enter the keystore entry of each key."),
    ).toBeTruthy();
  });
});
