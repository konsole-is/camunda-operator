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
        entries: [{ key: "access-key", path: "s3.client.default.access_key" }],
      },
    ]);
  });

  it("keeps a key that names two keystore entries, in order", () => {
    const onChange = vi.fn();
    const entries = [
      { key: "access-key", path: "s3.client.default.access_key" },
      { key: "access-key", path: "s3.client.backup.access_key" },
    ];
    render(
      <Host start={[{ secretName: "s3", entries }]} onChange={onChange} />,
    );
    expect(
      within(row(1))
        .getAllByLabelText("Keystore entry")
        .map((input) => (input as HTMLInputElement).value),
    ).toEqual(["s3.client.default.access_key", "s3.client.backup.access_key"]);

    fireEvent.change(within(row(1)).getByLabelText("Name of the Secret"), {
      target: { value: "s3-credentials" },
    });

    expect(onChange).toHaveBeenLastCalledWith([
      { secretName: "s3-credentials", entries },
    ]);
  });

  it("removes one entry and keeps the others", () => {
    const onChange = vi.fn();
    render(
      <Host
        start={[
          {
            secretName: "s3",
            entries: [
              { key: "a", path: "s3.a" },
              { key: "b", path: "s3.b" },
            ],
          },
        ]}
        onChange={onChange}
      />,
    );
    fireEvent.click(
      within(row(1)).getByRole("button", { name: "Remove entry 1" }),
    );
    expect(onChange).toHaveBeenLastCalledWith([
      { secretName: "s3", entries: [{ key: "b", path: "s3.b" }] },
    ]);
  });

  it("removes a Secret and keeps the entries of the Secret below it", () => {
    const onChange = vi.fn();
    render(
      <Host
        start={[
          { secretName: "s3", entries: [{ key: "a", path: "s3.a" }] },
          { secretName: "gcs", entries: [{ key: "b", path: "gcs.b" }] },
        ]}
        onChange={onChange}
      />,
    );
    fireEvent.click(screen.getByRole("button", { name: "Remove Secret 1" }));
    expect(onChange).toHaveBeenLastCalledWith([
      { secretName: "gcs", entries: [{ key: "b", path: "gcs.b" }] },
    ]);
    expect(
      (within(row(1)).getByLabelText("Keystore entry") as HTMLInputElement)
        .value,
    ).toBe("gcs.b");
  });

  it("shows the error of each row under its row, and ties it to the inputs of the entries", () => {
    render(
      <Host
        start={[{ secretName: "", entries: [{ key: "k", path: "" }] }]}
        errors={[
          { path: "0.secretName", message: "Enter the name of the Secret." },
          {
            path: "0.entries",
            message: "Enter the key and the keystore entry of each entry.",
          },
        ]}
        onChange={vi.fn()}
      />,
    );
    const described = (label: string) =>
      (
        within(row(1)).getByLabelText(label).getAttribute("aria-describedby") ??
        ""
      )
        .split(" ")
        .map((id) => document.getElementById(id)?.textContent);
    for (const label of ["Key in the Secret", "Keystore entry"]) {
      expect(described(label)).toEqual([
        "Without entries, ECK loads every key of the Secret under its own name.",
        "Enter the key and the keystore entry of each entry.",
      ]);
    }
    expect(
      within(row(1)).getByText("Enter the name of the Secret."),
    ).toBeTruthy();
    expect(
      within(row(1)).getByText(
        "Enter the key and the keystore entry of each entry.",
      ),
    ).toBeTruthy();
  });
});
