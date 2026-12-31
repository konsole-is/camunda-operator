import { cleanup, render, screen } from "@testing-library/react";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { ada, carl } from "../../../../test/fakes/people";
import NoAccessPage from "./page";

const person = vi.hoisted(() => ({ current: undefined as unknown }));
vi.mock("@/lib/auth/access", () => ({
  requirePage: async () => person.current,
}));
class Redirected extends Error {}
vi.mock("next/navigation", () => ({
  redirect: (path: string) => {
    throw new Redirected(path);
  },
}));

beforeEach(() => {
  person.current = undefined;
});
afterEach(cleanup);

it("tells a cluster manager that Setup is for admins", async () => {
  person.current = carl;
  render(await NoAccessPage());
  expect(
    screen.getByRole("heading", { name: "Setup is for admins" }),
  ).toBeTruthy();
  expect(
    screen.getByRole("link", { name: "Go to Fleet" }).getAttribute("href"),
  ).toBe("/fleet");
});

it("sends an admin to Setup, because the page is not true for them", async () => {
  person.current = ada;
  await expect(NoAccessPage()).rejects.toEqual(new Redirected("/setup"));
});
